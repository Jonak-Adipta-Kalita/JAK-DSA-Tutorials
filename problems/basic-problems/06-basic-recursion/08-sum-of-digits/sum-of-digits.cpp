#include <iostream>
using namespace std;

long long sum_of_digits(long long n)
{
	if (n == 0)
		return 0;

	return (n % 10) + sum_of_digits(n / 10);
}

int main()
{
	long long n;
	cout << ">> ";
	cin >> n;
	n = llabs(n);

	cout << sum_of_digits(n) << endl;

	return 0;
}
