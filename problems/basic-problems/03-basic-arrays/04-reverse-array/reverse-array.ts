const reverse_array_WithNewArray = (a: number[]) => {
	if (a.length <= 0) return;

	const reversed: number[] = []

	for (let i = a.length - 1; i >= 0; i--) {
		reversed.push(a[i])
	}

	a.splice(0, a.length, ...reversed)
};

const reverse_array_InPlace = (a: number[]) => {
	for (let i = 0; i < Math.floor(a.length / 2); i++) {
		const j = a.length - 1 - i;
		[a[i], a[j]] = [a[j], a[i]]
	}
};

const a: number[] = [1, 2, 2, 3, 3, 3];

reverse_array_WithNewArray(a)
console.log(a)

reverse_array_InPlace(a)
console.log(a)

export { };
