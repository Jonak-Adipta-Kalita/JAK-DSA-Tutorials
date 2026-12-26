#include <iostream>
using namespace std;

bool is_palindrome(int n)
{
	if (n < 0)
	{
		return false;
	}

	int temp = n;
	long long rev_num = 0;

	while (n > 0)
	{
		int digit = n % 10;
		n = n / 10;
		rev_num = (rev_num * 10) + digit;
	}

	return rev_num == temp;
}

int main()
{
	int n;
	cout << ">> ";
	cin >> n;

	cout << boolalpha << is_palindrome(n) << endl;

	return 0;
}
