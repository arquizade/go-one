package listeners

import laravel "go.laravel.com"

//nolint:gochecknoglobals // Framework registry, read by bootstrap.Options.
var All = []laravel.Listener{
	laravel.Listen(HandleExample),
}
