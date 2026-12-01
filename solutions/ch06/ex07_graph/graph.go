// Упражнение 6.7 — Кратчайший путь в графе (решение)
package graph

import (
	"maps"
	"slices"
)

// Reachable возвращает отсортированный список вершин, достижимых из from.
func Reachable(g map[string][]string, from string) []string {
	// visited — множество; заодно оно и есть ответ.
	visited := map[string]struct{}{from: {}}
	queue := []string{from}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		// g[cur] для вершины без исходящих рёбер вернёт nil — range по nil безопасен.
		for _, next := range g[cur] {
			if _, ok := visited[next]; ok {
				continue // уже были — без этой проверки на цикле зависли бы навсегда
			}
			visited[next] = struct{}{}
			queue = append(queue, next)
		}
	}
	return slices.Sorted(maps.Keys(visited))
}

// ShortestPath возвращает кратчайший путь от from до to или nil.
//
// BFS обходит вершины «слоями» по расстоянию от from, поэтому первый раз, когда
// мы достигаем вершину, мы достигаем её кратчайшим путём. Для восстановления пути
// запоминаем, откуда пришли в каждую вершину (parent).
func ShortestPath(g map[string][]string, from, to string) []string {
	if from == to {
		return []string{from}
	}
	// parent одновременно служит множеством посещённых вершин.
	parent := map[string]string{from: ""}
	queue := []string{from}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, next := range g[cur] {
			if _, seen := parent[next]; seen {
				continue
			}
			parent[next] = cur
			if next == to {
				return buildPath(parent, from, to)
			}
			queue = append(queue, next)
		}
	}
	return nil
}

// buildPath идёт по parent от to к from и разворачивает получившийся путь.
func buildPath(parent map[string]string, from, to string) []string {
	var path []string
	for v := to; v != from; v = parent[v] {
		path = append(path, v)
	}
	path = append(path, from)
	slices.Reverse(path)
	return path
}
