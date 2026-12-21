const n: number = 5;

const size = 2 * n - 1;

for (let i = 0; i < size; i++) {
	let row = "";

	for (let j = 0; j < size; j++) {
		const layer = Math.min(i, j, size - 1 - i, size - 1 - j);
		row += n - layer;
	}

	console.log(row);
}

export {};
