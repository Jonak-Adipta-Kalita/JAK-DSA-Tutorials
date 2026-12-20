const n: number = 5;

let start = 1;

for (let i = 0; i < n; i++) {
	if (i % 2 == 0) {
		start = 1;
	} else {
		start = 0;
	}

	let row: string = ""
	for (let j = 0; j <= i; j++) {
		row += start + " "
		start = 1 - start;
	}

	console.log(row)
}

export { };
