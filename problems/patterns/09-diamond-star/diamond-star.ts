const n: number = 5;

for (let i = 0; i < n; i++) {
	const spaces = " ".repeat(n - i);
	const stars = "*".repeat(2 * i + 1);

	console.log(spaces, stars, spaces)
}

for (let i = 0; i < n; i++) {
	const stars = "*".repeat(2 * (n - i) - 1);
	const spaces = " ".repeat(i + 1);

	console.log(spaces, stars, spaces)
}

export { };
