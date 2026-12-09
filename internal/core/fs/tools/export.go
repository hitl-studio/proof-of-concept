package tools

import (
	"poc/internal/core/fs/tools/list"
	"poc/internal/core/fs/tools/read"
	"poc/internal/core/fs/tools/search"
)

type List = list.Tool
type Read = read.Tool
type Search = search.Tool

type ListConfig = list.Config
type ReadConfig = read.Config
type SearchConfig = search.Config

func NewList(container list.Container, config list.Config) list.Tool {
	return list.New(container, config)
}

func NewRead(container read.Container, config read.Config) read.Tool {
	return read.New(container, config)
}

func NewSearch(container search.Container, config search.Config) search.Tool {
	return search.New(container, config)
}
