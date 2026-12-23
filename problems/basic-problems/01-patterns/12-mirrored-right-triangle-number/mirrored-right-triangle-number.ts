const n: number = 5;

for (let i = 0; i < n; i++) {
	const spaces = " ".repeat(2 * (n - i - 1));
	let row = "";

	for (let j = 1; j <= i + 1; j++) {
		row += j;
	}

	row += spaces;

	for (let j = i + 1; j >= 1; j--) {
		row += j;
	}

	console.log(row);
}

export {};
