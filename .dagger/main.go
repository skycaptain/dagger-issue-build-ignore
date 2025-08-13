package main

type MyProjectDev struct {
}

func New() *MyProjectDev {
	return &MyProjectDev{}
}

func (m *MyProjectDev) Test() *Test {
	return &Test{
		Dev: m,
	}
}

func (m *MyProjectDev) Build() *Build {
	return &Build{
		Dev: m,
	}
}
