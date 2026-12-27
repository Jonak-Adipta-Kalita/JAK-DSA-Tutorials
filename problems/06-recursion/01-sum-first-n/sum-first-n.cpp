#include <iostream>
using namespace std;

long long sum_first_n(int n)
{
  if (n <= 0)
    return 0;

  return n + sum_first_n(n - 1);
}

int main()
{
  int n;
  cout << ">> ";
  cin >> n;

  cout << sum_first_n(n) << endl;

  return 0;
}
