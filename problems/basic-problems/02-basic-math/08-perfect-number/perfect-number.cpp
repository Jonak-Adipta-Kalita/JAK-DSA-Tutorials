#include <bits/stdc++.h>
using namespace std;

bool is_perfect(int n)
{
	if (n < 2)
		return false;

	int sum = 0;

	for (int i = 1; i <= sqrt(n); i++)
	{
		if (n != i && n % i == 0)
		{
			sum += i;

			if (n / i != n && n / i != i)
			{
				sum += n / i;
			}
		}
	}

	return n == sum;
}

int main()
{
	int n;
	cout << ">> ";
	cin >> n;

	cout << boolalpha << is_perfect(n) << endl;

	return 0;
}
