#include <iostream>
#include <stdlib.h>
using namespace std;

int largest_digit(int n)
{
	n = llabs(n);
	if (n == 0)
	{
		return 0;
	}

	int dig = 0;

	while (n > 0)
	{
		int dig_ = n % 10;
		n /= 10;

		if (dig_ > dig)
			dig = dig_;
	}

	return dig;
}

int main()
{
	int n;
	cout << ">> ";
	cin >> n;

	cout << largest_digit(n) << endl;

	return 0;
}
