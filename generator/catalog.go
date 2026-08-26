package main

func catalog() []Exercise {
	var exercises []Exercise
	exercises = append(exercises, nivel1()...)
	exercises = append(exercises, nivel2()...)
	exercises = append(exercises, nivel3()...)
	exercises = append(exercises, nivel4()...)
	exercises = append(exercises, nivel5()...)
	return exercises
}
