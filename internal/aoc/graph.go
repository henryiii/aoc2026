package aoc

import "container/heap"

type item[N comparable] struct {
	node N
	dist int
}

type pq[N comparable] []item[N]

func (q pq[N]) Len() int           { return len(q) }
func (q pq[N]) Less(i, j int) bool { return q[i].dist < q[j].dist }
func (q pq[N]) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *pq[N]) Push(x any)        { *q = append(*q, x.(item[N])) }
func (q *pq[N]) Pop() any {
	old := *q
	it := old[len(old)-1]
	*q = old[:len(old)-1]
	return it
}

// Dijkstra returns the shortest distance from any source to each reachable node.
func Dijkstra[N comparable](sources []N, neighbors func(N) map[N]int) map[N]int {
	dist := map[N]int{}
	q := &pq[N]{}
	for _, s := range sources {
		dist[s] = 0
		heap.Push(q, item[N]{s, 0})
	}
	for q.Len() > 0 {
		cur := heap.Pop(q).(item[N])
		if cur.dist > dist[cur.node] {
			continue // stale entry
		}
		for next, w := range neighbors(cur.node) {
			if d := cur.dist + w; func() bool { old, ok := dist[next]; return !ok || d < old }() {
				dist[next] = d
				heap.Push(q, item[N]{next, d})
			}
		}
	}
	return dist
}
