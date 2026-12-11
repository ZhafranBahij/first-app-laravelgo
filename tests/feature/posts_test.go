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
