package lox

func ExampleLox_anonymousClosure() {
	lox := New()
	lox.Run(`
		var step = 100;
		fun counter() {
			var total = 10;
			return fun(step) {
				total = total + step;
				return total;
			};
		}
		var add = counter();
		print add(2);
		print add(3);
		print step;
	`)
	// Output:
	// 12
	// 15
	// 100
}
