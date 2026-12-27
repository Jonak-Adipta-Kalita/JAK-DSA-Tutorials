const n: number = 5;

for (let i = 0; i < n; i++) {
    let row = "";

    for (let j = 1; j <= n - i; j++) {
        row += "*";
    }

    console.log(row);
}

export {};
