let a = [54, 23, 32, 45, 8, 4, 54, 5];

for (let i = 0; i < a.length; i++) {
    let toSwap = false;

    for (let j = 0; j < a.length - i - 1; j++) {
        if (a[j] > a[j + 1]) {
            [a[j], a[j + 1]] = [a[j + 1], a[j]];
            toSwap = true;
        }

        console.log(a);
    }

    if (!toSwap) break;

    console.log();
}
