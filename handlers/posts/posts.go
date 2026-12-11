package posts

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type PostForm struct {
	Title       string  `json:"title"`
	Description *string `json:"description"`
}

func (form *PostForm) Rules() validation.Rules {
	return validation.For(form,
		rule.Field(&form.Title, rule.Required, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().With("user").Latest("created_at").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	canCreate, err := auth.Can(r, models.CreatePost())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Index", inertia.Props{
		"posts": posts,
		"can":   map[string]bool{"create": canCreate},
	})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.CreatePost()); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.CreatePost()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PostForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	post := models.Post{UserID: &user.ID, Title: form.Title, Description: form.Description}

	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Post created.")

	return web.RedirectRoute("posts.show", "post", &post)
}

func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &post, "user"); err != nil {
		return web.Fail(err)
	}

	canUpdate, err := auth.Can(r, models.UpdatePost(&post))
	if err != nil {
		return web.Fail(err)
	}

	canDelete, err := auth.Can(r, models.DeletePost(&post))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Show", inertia.Props{
		"post": post,
		"can":  map[string]bool{"update": canUpdate, "delete": canDelete},
	})
}

func Edit(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdatePost(&post)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Edit", inertia.Props{"post": post})
}

func Update(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdatePost(&post)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PostForm]()
	if err != nil {
		return web.Fail(err)
	}

	post.Title = form.Title
	post.Description = form.Description
	if err := model.Save(r, &post); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Post updated.")

	return web.RedirectRoute("posts.show", "post", &post)
}

func Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeletePost(&post)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &post); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Post deleted.")

	return web.RedirectRoute("posts.index")
}
