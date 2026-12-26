#include <iostream>
#include <math.h>
using namespace std;

bool is_prime(int n, int x)
{
	if (x > sqrt(n))
	{
		return true;
	}

	if (n % x == 0)
	{
		return false;
	}

	return is_prime(n, x + 1);
}

int main()
{
	int n;
	cout << ">> ";
	cin >> n;

	if (n <= 1)
	{
		cout << boolalpha << false << endl;
	}
	else
	{

		cout << boolalpha << is_prime(n, 2) << endl;
	}

	return 0;
}
