package router

import (
	prH "github.com/K1la/avito-tech-internship/internal/api/handlers/pr"
	teamH "github.com/K1la/avito-tech-internship/internal/api/handlers/team"
	userH "github.com/K1la/avito-tech-internship/internal/api/handlers/user"

	"github.com/gin-gonic/gin"
)

func New(th *teamH.Handler, uh *userH.Handler, prh *prH.Handler) *gin.Engine {
	e := gin.New()
	e.Use(gin.Recovery(), gin.Logger())

	// team routes
	team := e.Group("/team")
	{
		team.POST("/add", th.CreateTeam)
		team.GET("/get", th.GetTeam)
	}

	// users routes
	users := e.Group("/users")
	{
		users.POST("/setIsActive", uh.SetUserActive)
		users.GET("/getReview", uh.GetUserReviews)
	}

	// pr routes
	pr := e.Group("/pullRequest")
	{
		pr.POST("/create", prh.CreatePullRequest)
		pr.POST("/merge", prh.MergePullRequest)
		pr.POST("/reassign", prh.ReassignReviewer)
	}

	return e
}
