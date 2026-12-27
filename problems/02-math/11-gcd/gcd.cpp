#include <iostream>
#include <cstdlib>
using namespace std;

int gcd_brute_force(int a, int b)
{
	a = abs(a);
	b = abs(b);

	if (a == 0)
		return b;
	if (b == 0)
		return a;

	for (int i = min(a, b); i > 1; i--)
	{
		if (a % i == 0 && b % i == 0)
		{
			return i;
		}
	}

	return 1;
}

int gcd_euclidean(int a, int b)
{
	a = abs(a);
	b = abs(b);

	while (a > 0 && b > 0)
	{
		if (a > b)
			a = a % b;
		else
			b = b % a;
	}

	if (a == 0)
		return b;
	else
		return a;
}

int main()
{
	int a, b;
	cout << ">> ";
	cin >> a >> b;

	cout << gcd_brute_force(a, b) << endl;
	cout << gcd_euclidean(a, b) << endl;

	return 0;
}
