package internal

func (p *ProjectActor) registerRoutes() {
	p.registerConfigRoutes()
	p.registerAuthRoutes()
	p.registerOrderRoutes()
}
