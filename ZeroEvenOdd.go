type ZeroEvenOdd struct {
	n        int
    semZero chan struct {}
    semEven chan struct {}
    semOdd chan struct {}
}

func NewZeroEvenOdd(n int) *ZeroEvenOdd {
	zeo := &ZeroEvenOdd{
		n:        n,
        semZero: make(chan struct {}, 1),
        semEven: make(chan struct {}), 
        semOdd: make(chan struct {}), 
	}
	zeo.semZero <- struct{}{}
    return zeo
}

func (z *ZeroEvenOdd) Zero(printNumber func(int)) {
    for i := 1; i <= z.n; i++ {
        <-z.semZero
        printNumber(0)

        if i % 2 == 1 {
            z.semOdd <- struct {}{}
 } else {
    z.semEven <- struct {}{}
 }
    }
}

func (z *ZeroEvenOdd) Even(printNumber func(int)) {
    for i := 2; i <= z.n; i += 2 {
        <-z.semEven 
        printNumber(i)
        z.semZero <- struct {}{}
    }
}

func (z *ZeroEvenOdd) Odd(printNumber func(int)) {
    for i := 1; i <= z.n; i += 2 {
        <-z.semOdd 
        printNumber(i)
        z.semZero <- struct {}{}
    }
}
