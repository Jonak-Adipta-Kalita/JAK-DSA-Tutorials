#include <iostream>
#include <cstdlib>
using namespace std;

long long lcm(int a, int b)
{
	if (a == 0 || b == 0)
		return 0;

	long long x = abs((long long)a);
	long long y = abs((long long)b);
	long long mul = x * y;
	long long gcd = 1;

	while (x > 0 && y > 0)
	{
		if (x > y)
			x = x % y;
		else
			y = y % x;
	}

	if (x == 0)
		gcd = y;
	else
		gcd = x;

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
