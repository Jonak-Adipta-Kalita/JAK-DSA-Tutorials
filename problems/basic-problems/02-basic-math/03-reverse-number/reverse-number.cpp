#include <iostream>
using namespace std;

long long reverse_number(int n)
{
	bool isNegative = (n < 0);

	long long num = llabs((long long)n);

	long long revNum = 0;

	while (num > 0)
	{
		int digit = num % 10;
		num = num / 10;
		revNum = (revNum * 10) + digit;
	}

	if (isNegative)
	{
		return -revNum;
	}

	return revNum;
}

int main()
{
	int n;
	cout << ">> ";
	cin >> n;

	cout << reverse_number(n) << endl;

	return 0;
}
