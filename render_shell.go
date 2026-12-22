//purity:shell

package main

import "html/template"

func CardImg(address string, eager, first bool) template.HTML {
	return ImgTag(cardAttrs(address, eager, first))
}
