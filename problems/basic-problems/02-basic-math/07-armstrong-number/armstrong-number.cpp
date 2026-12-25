#include <iostream>
using namespace std;

bool isArmstrong(int n)
{
	if (n < 0)
		return false;
	if (n == 0)
		return true;

	int original = n;
	int temp = n;
	int digits = 0;

	while (temp > 0)
	{
		digits++;
		temp /= 10;
	}

	temp = n;
	long long sum = 0;

	while (temp > 0)
	{
		int digit = temp % 10;
		long long powerValue = 1;

		for (int i = 0; i < digits; i++)
		{
			powerValue *= digit;
		}

		sum += powerValue;
		temp /= 10;
	}

	return sum == original;
}

int main()
{
	int n;
	cout << ">> ";
	cin >> n;

	cout << boolalpha << isArmstrong(n) << endl;

	return 0;
}