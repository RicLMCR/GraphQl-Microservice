package main

import (
	"log"
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"

	"github.com/RicLMCR/bookservice/graph"
	"github.com/RicLMCR/bookservice/internal/auth"
	"github.com/RicLMCR/bookservice/internal/store"
)

func main() {
	s := store.New()

	srv := handler.NewDefaultServer(
		graph.NewExecutableSchema(
			graph.Config{Resolvers: &graph.Resolver{Store: s}},
		),
	)

	http.Handle("/", playground.Handler("GraphQL Playground", "/query"))
	http.Handle("/query", auth.Middleware(srv))

	log.Println("🚀 Server running at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
