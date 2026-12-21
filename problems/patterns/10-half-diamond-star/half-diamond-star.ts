const n: number = 5;

for (let i = 0; i < n; i++) {
	let row = "";
	for (let j = 0; j <= i; j++) {
		row += "*";
	}

	console.log(row);
}

for (let i = 0; i < n; i++) {
	let row = "";
	for (let j = 0; j <= n - i - 1; j++) {
		row += "*";
	}

	console.log(row);
}

export { };
