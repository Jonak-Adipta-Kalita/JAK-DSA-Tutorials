const n: number = 5;

for (let i = 0; i < n; i++) {
	let row = "";

	for (let j = 0; j <= i; j++) {
		row += (i + j + 1) % 2;
	}

	console.log(row);
}

export {};
