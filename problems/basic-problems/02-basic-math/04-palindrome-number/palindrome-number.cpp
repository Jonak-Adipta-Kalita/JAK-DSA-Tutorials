#include <iostream>
using namespace std;

bool is_palindrome(int n)
{
	if (n < 0)
	{
		return false;
	}

	int temp = n;
	long long revNum = 0;

	while (n > 0)
	{
		int digit = n % 10;
		n = n / 10;
		revNum = (revNum * 10) + digit;
	}

	return revNum == temp;
}

int main()
{
	int n;
	cout << ">> ";
	cin >> n;

	cout << boolalpha << is_palindrome(n) << endl;

	return 0;
}
