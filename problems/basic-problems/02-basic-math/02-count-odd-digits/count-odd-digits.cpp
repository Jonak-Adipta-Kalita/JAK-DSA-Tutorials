#include <iostream>
#include <stdlib.h>
using namespace std;

int count_odd_digits(int n)
{
	long long num = llabs((long long)n);

	if (num == 0)
	{
		return 0;
	}

	int counter = 0;

	while (num > 0)
	{
		int digit = num % 10;
		num = num / 10;

		if (digit % 2 != 0)
		{
			counter++;
		}
	}

	return counter;
}

int main()
{
	int n;
	cout << ">> ";
	cin >> n;

	cout << count_odd_digits(n) << endl;

	return 0;
}
