#include <iostream>
using namespace std;

int main() {
  int n;
  cout << ">> ";
  cin >> n;

  for (int i = 0; i < n; i++) {
    string spaces, stars;

    for (int j = 0; j < n - i - 1; j++) {
      spaces += ' ';
    }

    for (int j = 0; j < 2 * i + 1; j++) {
      stars += '*';
    }

    cout << spaces << stars << spaces << endl;
  }

  for (int i = 1; i < n; i++) {
    string spaces, stars;

    for (int j = 0; j < 2 * (n - i) - 1; j++) {
      stars += '*';
    }

    for (int j = 0; j < i; j++) {
      spaces += ' ';
    }

    cout << spaces << stars << spaces << endl;
  }

  return 0;
}
