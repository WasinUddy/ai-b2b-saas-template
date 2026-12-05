package scaffold

func genHandler(opts Options) (string, error) {
	routeBase := "/api/v1/" + opts.Names.PluralKebab
	return buildHandlerSource(opts, routeBase)
}
