#include <iostream>
using namespace std;

long long reverse_number(int n)
{
	bool is_negative = (n < 0);

	long long num = llabs((long long)n);

	long long rev_num = 0;

	while (num > 0)
	{
		int digit = num % 10;
		num = num / 10;
		rev_num = (rev_num * 10) + digit;
	}

	if (is_negative)
	{
		return -rev_num;
	}

	return rev_num;
}

int main()
{
	int n;
	cout << ">> ";
	cin >> n;

	cout << reverse_number(n) << endl;

	return 0;
}
