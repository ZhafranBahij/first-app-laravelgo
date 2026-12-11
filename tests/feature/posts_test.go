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
		AssertProp("posts.0.title", "Hello World").
		AssertProp("can.create", false)
}

func TestThePostsPageShowsEachAuthor(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) { user.Name = "Jane Doe" })
	client.Create(factories.Post, ownedBy(user))

	client.Get("/posts").AssertProp("posts.0.user.name", "Jane Doe")
}

func TestTheCreatePostPageRenders(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.Author)

	client.ActingAs(&author).Get("/posts/create").AssertOK().AssertInertia("Posts/Create")
}

func TestAnAuthorCanCreateAPost(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.Author, func(user *models.User) { user.Name = "Jane Doe" })

	client.ActingAs(&author).Post("/posts", url.Values{
		"title":       {"Hello World"},
		"description": {"First post."},
	}).
		AssertOK().
		AssertInertia("Posts/Show").
		AssertProp("post.title", "Hello World").
		AssertProp("post.user_id", author.ID).
		AssertProp("post.user.name", "Jane Doe").
		AssertFlash("toast", "Post created.")

	client.AssertDatabaseHas("posts", db.Values{"title": "Hello World", "description": "First post.", "user_id": author.ID})
}

func TestAPostCanBeCreatedWithoutADescription(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.Author)

	client.ActingAs(&author).Post("/posts", url.Values{"title": {"No Description"}, "description": {""}}).
		AssertOK().
		AssertProp("post.description", nil)

	client.AssertDatabaseHas("posts", db.Values{"title": "No Description", "description": nil})
}

func TestCreatingAPostRequiresAValidTitle(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.Author)
	authorClient := client.ActingAs(&author)

	authorClient.From("/posts/create").Post("/posts", url.Values{"title": {""}}).
		AssertRedirectBackWithErrors("title")

	authorClient.From("/posts/create").Post("/posts", url.Values{"title": {strings.Repeat("a", 256)}}).
		AssertRedirectBackWithErrors("title")

	client.AssertDatabaseCount("posts", 0)
}

func TestGuestsMustLogInToCreatePosts(t *testing.T) {
	client := tests.New(t)

	client.Get("/posts/create").AssertRedirect("/login")
	client.Post("/posts", url.Values{"title": {"Anonymous"}}).AssertRedirect("/login")

	client.AssertDatabaseCount("posts", 0)
}

func TestUsersWithoutTheCreatePermissionCannotCreatePosts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	userClient := client.ActingAs(&user)

	userClient.Get("/posts").AssertProp("can.create", false)
	userClient.Get("/posts/create").AssertForbidden()
	userClient.Post("/posts", url.Values{"title": {"Not allowed"}}).AssertForbidden()

	client.AssertDatabaseCount("posts", 0)
}

func TestAPostCanBeShown(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	client.Get(postPath(post)).
		AssertOK().
		AssertInertia("Posts/Show").
		AssertProp("post.id", post.ID).
		AssertProp("post.title", post.Title).
		AssertProp("can.update", false).
		AssertProp("can.delete", false)
}

func TestAMissingPostReturnsNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/posts/999999").AssertNotFound()
}

func TestTheEditPostPageRenders(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.Author)
	post := client.Create(factories.Post, ownedBy(author))

	client.ActingAs(&author).Get(postPath(post)+"/edit").
		AssertOK().
		AssertInertia("Posts/Edit").
		AssertProp("post.id", post.ID)
}

func TestAnAuthorCanUpdateTheirPost(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.Author)
	post := client.Create(factories.Post, ownedBy(author))

	client.ActingAs(&author).Put(postPath(post), url.Values{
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
	author := client.Create(factories.Author)
	post := client.Create(factories.Post, ownedBy(author))

	client.ActingAs(&author).From(postPath(post)+"/edit").Put(postPath(post), url.Values{"title": {""}}).
		AssertRedirectBackWithErrors("title")

	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": post.Title})
}

func TestAnAuthorCanDeleteTheirPost(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.Author)
	post := client.Create(factories.Post, ownedBy(author))

	client.ActingAs(&author).Delete(postPath(post)).
		AssertRedirect("/posts").
		AssertInertia("Posts/Index").
		AssertFlash("toast", "Post deleted.")

	client.AssertDatabaseMissing("posts", db.Values{"id": post.ID})
}

func TestGuestsMustLogInToManagePosts(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	client.Get(postPath(post) + "/edit").AssertRedirect("/login")
	client.Put(postPath(post), url.Values{"title": {"Guest edit"}}).AssertRedirect("/login")
	client.Delete(postPath(post)).AssertRedirect("/login")

	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": post.Title})
}

func TestAuthorsCannotManageOtherPeoplesPosts(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.Author)
	author := client.Create(factories.Author)
	ownedPost := client.Create(factories.Post, ownedBy(owner))
	guestPost := client.Create(factories.Post)
	authorClient := client.ActingAs(&author)

	for _, post := range []models.Post{ownedPost, guestPost} {
		authorClient.Get(postPath(post)).AssertProp("can.update", false).AssertProp("can.delete", false)
		authorClient.Get(postPath(post) + "/edit").AssertForbidden()
		authorClient.Put(postPath(post), url.Values{"title": {"Hijacked"}}).AssertForbidden()
		authorClient.Delete(postPath(post)).AssertForbidden()

		client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": post.Title})
	}
}

func TestUsersWithoutRolesCannotManageTheirOwnPosts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	post := client.Create(factories.Post, ownedBy(user))
	userClient := client.ActingAs(&user)

	userClient.Get(postPath(post)).AssertProp("can.update", false).AssertProp("can.delete", false)
	userClient.Put(postPath(post), url.Values{"title": {"Edited"}}).AssertForbidden()
	userClient.Delete(postPath(post)).AssertForbidden()
}

func TestAdminsCanManageAnyPost(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Admin)
	owner := client.Create(factories.Author)
	ownedPost := client.Create(factories.Post, ownedBy(owner))
	guestPost := client.Create(factories.Post)
	adminClient := client.ActingAs(&admin)

	for _, post := range []models.Post{ownedPost, guestPost} {
		adminClient.Get(postPath(post)).AssertProp("can.update", true).AssertProp("can.delete", true)
		adminClient.Put(postPath(post), url.Values{"title": {"Moderated"}}).AssertOK()
		client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": "Moderated"})

		adminClient.Delete(postPath(post)).AssertRedirect("/posts")
		client.AssertDatabaseMissing("posts", db.Values{"id": post.ID})
	}
}

func postPath(post models.Post) string {
	return fmt.Sprintf("/posts/%d", post.ID)
}

func ownedBy(user models.User) func(*models.Post) {
	return func(post *models.Post) { post.UserID = &user.ID }
}
