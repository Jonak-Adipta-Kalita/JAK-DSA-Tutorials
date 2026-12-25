#include <iostream>
using namespace std;

long long lcm(int a, int b)
{
	int mul = a * b;
	int gcd = 1;

	while (a > 0 && b > 0)
	{
		if (a > b)
			a %= b;
		else
			b %= a;
	}

	if (a == 0)
		gcd = b;
	else
		gcd = a;

	return mul / gcd;
}

int main()
{
	int a, b;
	cout << ">> ";
	cin >> a >> b;

	cout << lcm(a, b) << endl;

	return 0;
}
