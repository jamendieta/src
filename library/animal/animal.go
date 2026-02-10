package animal

type Animal interface {
	Sonido()
}

type Perro struct {
	Nombre string
}

func (p *Perro) Sonido() {
	println(p.Nombre + " hace: Guau")
}

type Gato struct {
	Nombre string
}

func (g *Gato) Sonido() {
	println(g.Nombre + " hace: Miau")
}

func HacerSonido(a Animal) {
	a.Sonido()
}
