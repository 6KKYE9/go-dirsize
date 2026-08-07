package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// 统计目录下每个一级子目录（含根本身）占用的字节数。
// 返回 path->size 的映射，size 是其中所有文件的累加。
func dirSizes(root string) (map[string]int64, int64, error) {
	sizes := map[string]int64{}
	var total int64
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		total += info.Size()
		// 归到它所属的一级子目录
		rel, e := filepath.Rel(root, path)
		if e != nil {
			rel = path
		}
		top := root
		if rel != "." && rel != "" {
			// 取一级子目录名（不递归，只算到顶层）
			first := rel
			if idx := strings.IndexRune(rel, filepath.Separator); idx >= 0 {
				first = rel[:idx]
			}
			top = filepath.Join(root, first)
		}
		sizes[top] += info.Size()
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return sizes, total, nil
}

func humanSize(b int64) string {
	const u = 1024
	if b < u {
		return fmt.Sprintf("%d B", b)
	}
	f := float64(b)
	units := []string{"B", "KiB", "MiB", "GiB", "TiB"}
	i := 0
	for f >= u && i < len(units)-1 {
		f /= u
		i++
	}
	return fmt.Sprintf("%.1f %s", f, units[i])
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("用法: go-dirsize <目录>")
		return
	}
	if args[0] == "-h" || args[0] == "--help" {
		fmt.Println("go-dirsize 按一级子目录统计占用空间")
		return
	}
	sizes, total, err := dirSizes(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	type kv struct {
		k string
		v int64
	}
	var pairs []kv
	for k, v := range sizes {
		pairs = append(pairs, kv{k, v})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].v > pairs[j].v })
	for _, p := range pairs {
		fmt.Printf("%-10s %s\n", humanSize(p.v), p.k)
	}
	fmt.Printf("%-10s %s\n", humanSize(total), "总计")
}
