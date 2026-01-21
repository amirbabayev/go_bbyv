package main 

type Foo struct {
    firstFinished chan struct{}
    secondFinished chan struct{}
}

func NewFoo() *Foo {
    return &Foo{
    firstFinished: make (chan struct{}),
    secondFinished: make (chan struct{}),
    }
}

func (f *Foo) First(printFirst func()) {
	// Do not change this line
	printFirst()

    close(f.firstFinished)
}

func (f *Foo) Second(printSecond func()) {
	<-f.firstFinished
    printSecond()
    close(f.secondFinished)
}

func (f *Foo) Third(printThird func()) {
	// Do not change this line
    <-f.secondFinished
	printThird()
    
}
