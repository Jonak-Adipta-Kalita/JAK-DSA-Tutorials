let a = [54, 23, 32, 45, 8, 4, 54, 5];

for (let i = 1; i < a.length; i++) {
    let key = a[i];
    let j = i - 1;

    while (j >= 0 && a[j] > key) {
        a[j + 1] = a[j];
        j -= 1;
    }

    a[j + 1] = key;
}

console.log("sorted", a);
