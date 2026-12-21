let a = [54, 23, 32, 45, 8, 4, 54, 5];

for (let i = 0; i < a.length - 1; i++) {
    let smallest_i = i;

    for (let j = i + 1; j < a.length; j++) {
        if (a[j] < a[smallest_i]) {
            smallest_i = j;
        }
    }

    [a[smallest_i], a[i]] = [a[i], a[smallest_i]];
}

console.log("sorted", a);
