package main

import "fmt"

type QueryBuilder interface {
	Where(field string, value any) QueryBuilder
	Clone() QueryBuilder
	Build() string
}

type MySQLQuery struct {
	table  string
	filter []string
}

func (q *MySQLQuery) Where(field string, value any) QueryBuilder {
	panic("implement me")
}

func (q *MySQLQuery) Build() string {
	panic("implement me")
}

func (q *MySQLQuery) Clone() QueryBuilder {
	copyFilters := append([]string{}, q.filter...)

	return &MySQLQuery{
		table:  q.table,
		filter: copyFilters,
	}
}

type MongoQuery struct {
	collection string
	filter     []string
}

func (q *MongoQuery) Where(field string, value any) QueryBuilder {
	panic("implement me")
}

func (q *MongoQuery) Build() string {
	panic("implement me")
}

func (q *MongoQuery) Clone() QueryBuilder {
	copyFilters := append([]string{}, q.filter...)

	return &MongoQuery{
		collection: q.collection,
		filter:     copyFilters,
	}
}

func BuildAdminQuery(q QueryBuilder) string {
	copy := q.Clone()

	copy.Where("role", "admin")

	return copy.Build()
}

func main() {
	mysql := &MySQLQuery{
		table: "users",
	}

	query := BuildAdminQuery(mysql)

	fmt.Println(query)
}
