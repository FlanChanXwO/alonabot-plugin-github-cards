// Package handler 装配 GitHub Cards 的聊天命令和链接预览。
package handler

import "github.com/AlonaBot/AlonaBot/sdk"

// Register 注册聊天命令和 GitHub 链接预览规则。
//
// 参数：
//   - p：承载交互路由的 SDK 插件实例。
func Register(p *sdk.Plugin) {
	for _, route := range routes {
		switch route.routeType {
		case commandRoute:
			command := p.Command(route.value).Menu().Description(route.description)
			for _, alias := range route.aliases {
				command.Alias(alias)
			}
			if route.rule != nil {
				command.Rule(route.rule)
			}
			command.Handle(route.handle)
		case regexRoute:
			regex := p.Regex(route.value)
			if route.rule != nil {
				regex.Rule(route.rule)
			}
			regex.Handle(route.handle.(func(*sdk.RegexContext) error))
		}
	}
}
