#include <iostream>
#include <stdlib.h>
using namespace std;

int count_all_digits(int n)
{
	long long num = llabs((long long)n);

	if (num == 0)
	{
		return 1;
	}

	int counter = 0;

	while (num > 0)
	{
		counter++;
		num = num / 10;
	}

	return counter;
}

int main()
{
	int n;
	cout << ">> ";
	cin >> n;

	cout << count_all_digits(n) << endl;

	return 0;
}
