type FooBar struct {
	n int
    fooGate chan struct {}
    barGate chan struct {}
}

func NewFooBar(n int) *FooBar {
    fb := &FooBar{
        n:  n,
        fooGate: make(chan struct{}, 1),
        barGate: make(chan struct{}, 1),
    }

    fb.fooGate <- struct{}{}
	return fb
}

func (fb *FooBar) Foo(printFoo func()) {
	for i := 0; i < fb.n; i++ {
        <-fb.fooGate
		// printFoo() outputs "foo". Do not change or remove this line.
        printFoo()

         fb.barGate <- struct{}{}
	}
}

func (fb *FooBar) Bar(printBar func()) {
	for i := 0; i < fb.n; i++ {
        <-fb.barGate
		// printBar() outputs "bar". Do not change or remove this line.
        printBar()

        fb.fooGate <- struct{}{}
	}
}
