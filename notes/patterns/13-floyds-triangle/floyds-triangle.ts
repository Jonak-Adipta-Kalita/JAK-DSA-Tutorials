const n: number = 5;

let num = 1;

for (let i = 0; i < n; i++) {
	let row = "";

	for (let j = 0; j <= i; j++) {
		row += num + " ";
		num++;
	}

	console.log(row);
}

export {};
