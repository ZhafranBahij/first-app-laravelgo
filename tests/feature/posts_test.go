package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestThePostsPageListsPosts(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post, func(post *models.Post) { post.Title = "Hello World" })

	client.Get("/posts").
		AssertOK().
		AssertInertia("Posts/Index").
		AssertProp("posts.0.id", post.ID).
		AssertProp("posts.0.title", "Hello World")
}

func TestTheCreatePostPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/posts/create").AssertOK().AssertInertia("Posts/Create")
}

func TestAPostCanBeCreated(t *testing.T) {
	client := tests.New(t)

	client.Post("/posts", url.Values{
		"title":       {"Hello World"},
		"description": {"First post."},
	}).
		AssertOK().
		AssertInertia("Posts/Show").
		AssertProp("post.title", "Hello World").
		AssertFlash("toast", "Post created.")

	client.AssertDatabaseHas("posts", db.Values{"title": "Hello World", "description": "First post."})
}

func TestAPostCanBeCreatedWithoutADescription(t *testing.T) {
	client := tests.New(t)

	client.Post("/posts", url.Values{"title": {"No Description"}, "description": {""}}).
		AssertOK().
		AssertProp("post.description", nil)

	client.AssertDatabaseHas("posts", db.Values{"title": "No Description", "description": nil})
}

func TestCreatingAPostRequiresAValidTitle(t *testing.T) {
	client := tests.New(t)

	client.From("/posts/create").Post("/posts", url.Values{"title": {""}}).
		AssertRedirectBackWithErrors("title")

	client.From("/posts/create").Post("/posts", url.Values{"title": {strings.Repeat("a", 256)}}).
		AssertRedirectBackWithErrors("title")

	client.AssertDatabaseCount("posts", 0)
}

func TestAPostCanBeShown(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	client.Get(postPath(post)).
		AssertOK().
		AssertInertia("Posts/Show").
		AssertProp("post.id", post.ID).
		AssertProp("post.title", post.Title)
}

func TestAMissingPostReturnsNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/posts/999999").AssertNotFound()
}

func TestTheEditPostPageRenders(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	client.Get(postPath(post)+"/edit").
		AssertOK().
		AssertInertia("Posts/Edit").
		AssertProp("post.id", post.ID)
}

func TestAPostCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	client.Put(postPath(post), url.Values{
		"title":       {"Updated Title"},
		"description": {"Updated description."},
	}).
		AssertOK().
		AssertInertia("Posts/Show").
		AssertFlash("toast", "Post updated.")

	client.AssertDatabaseHas("posts", db.Values{
		"id":          post.ID,
		"title":       "Updated Title",
		"description": "Updated description.",
	})
}

func TestUpdatingAPostRequiresATitle(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	client.From(postPath(post)+"/edit").Put(postPath(post), url.Values{"title": {""}}).
		AssertRedirectBackWithErrors("title")

	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": post.Title})
}

func TestAPostCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	client.Delete(postPath(post)).
		AssertRedirect("/posts").
		AssertInertia("Posts/Index").
		AssertFlash("toast", "Post deleted.")

	client.AssertDatabaseMissing("posts", db.Values{"id": post.ID})
}

func postPath(post models.Post) string {
	return fmt.Sprintf("/posts/%d", post.ID)
}

func TestAPostCreatedByALoggedInUserBelongsToThem(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) { user.Name = "Jane Doe" })

	client.ActingAs(&user).Post("/posts", url.Values{"title": {"Mine"}}).
		AssertOK().
		AssertProp("post.user_id", user.ID).
		AssertProp("post.user.name", "Jane Doe")

	client.AssertDatabaseHas("posts", db.Values{"title": "Mine", "user_id": user.ID})
}

func TestAPostCreatedByAGuestHasNoUser(t *testing.T) {
	client := tests.New(t)

	client.Post("/posts", url.Values{"title": {"Anonymous"}}).
		AssertOK().
		AssertProp("post.user_id", nil)

	client.AssertDatabaseHas("posts", db.Values{"title": "Anonymous", "user_id": nil})
}

func TestThePostsPageShowsEachAuthor(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) { user.Name = "Jane Doe" })
	client.Create(factories.Post, ownedBy(user))

	client.Get("/posts").AssertProp("posts.0.user.name", "Jane Doe")
}

func TestOnlyTheOwnerCanManageTheirPost(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	post := client.Create(factories.Post, ownedBy(owner))

	client.Get(postPath(post)).AssertProp("can.update", false).AssertProp("can.delete", false)
	client.Get(postPath(post) + "/edit").AssertForbidden()
	client.Put(postPath(post), url.Values{"title": {"Guest edit"}}).AssertForbidden()
	client.Delete(postPath(post)).AssertForbidden()

	otherClient := client.ActingAs(&other)
	otherClient.Get(postPath(post) + "/edit").AssertForbidden()
	otherClient.Put(postPath(post), url.Values{"title": {"Hijacked"}}).AssertForbidden()
	otherClient.Delete(postPath(post)).AssertForbidden()

	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": post.Title})

	ownerClient := client.ActingAs(&owner)
	ownerClient.Get(postPath(post)).AssertProp("can.update", true).AssertProp("can.delete", true)
	ownerClient.Put(postPath(post), url.Values{"title": {"Owner edit"}}).AssertOK()
	ownerClient.Delete(postPath(post)).AssertRedirect("/posts")

	client.AssertDatabaseMissing("posts", db.Values{"id": post.ID})
}

func TestAnyoneCanManageAGuestPost(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	post := client.Create(factories.Post)

	client.Get(postPath(post)).AssertProp("can.update", true).AssertProp("can.delete", true)
	client.ActingAs(&user).Put(postPath(post), url.Values{"title": {"Edited by user"}}).AssertOK()

	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": "Edited by user"})
}

func ownedBy(user models.User) func(*models.Post) {
	return func(post *models.Post) { post.UserID = &user.ID }
}
