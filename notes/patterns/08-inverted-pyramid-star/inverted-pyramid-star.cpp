#include <iostream>
using namespace std;

int main() {
  int n;
  cout << ">> ";
  cin >> n;

  for (int i = 0; i < n; i++) {
    string spaces, stars;

    for (int j = 0; j < 2 * (n - i) - 1; j++) {
      stars += '*';
    }

    for (int j = 0; j <= i; j++) {
      spaces += ' ';
    }

    cout << spaces << stars << spaces << endl;
  }

  return 0;
}
