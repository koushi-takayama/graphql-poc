package main

import (
	"log"
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"tst2/graph"
)

func main() {
	// リゾルバーを作成
	resolver := graph.NewResolver()

	// GraphQLサーバーを作成
	srv := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{Resolvers: resolver}))

	// GraphQLエンドポイント
	http.Handle("/graphql", srv)

	// GraphQL Playground（開発用UI）
	http.Handle("/", playground.Handler("GraphQL playground", "/graphql"))

	log.Println("GraphQLサーバーが起動しました: http://localhost:8080")
	log.Println("GraphQL Playground: http://localhost:8080/")
	log.Println("GraphQL API: http://localhost:8080/graphql")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
