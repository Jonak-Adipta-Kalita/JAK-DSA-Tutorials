const n: number = 5;

for (let i = 0; i < n; i++) {
	const stars = "*".repeat(i + 1);
	const spaces = " ".repeat(2 * (n - i - 1));

	console.log(stars + spaces + stars);
}

for (let i = 1; i < n; i++) {
	const stars = "*".repeat(n - i);
	const spaces = " ".repeat(2 * i);

	console.log(stars + spaces + stars);
}

export {};
