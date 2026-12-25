#include <iostream>
#include <string>
#include <vector>
using namespace std;

string factorial(int n)
{
	// digits are stored in reverse order, so any size fits
	vector<int> digits = {1};

	for (int i = 2; i <= n; i++)
	{
		long long carry = 0;

		for (int &d : digits)
		{
			long long product = (long long)d * i + carry;
			d = product % 10;
			carry = product / 10;
		}

		while (carry > 0)
		{
			digits.push_back(carry % 10);
			carry /= 10;
		}
	}

	string result;

	for (auto it = digits.rbegin(); it != digits.rend(); ++it)
	{
		result += to_string(*it);
	}

	return result;
}

int main()
{
	int n;
	cout << ">> ";
	cin >> n;

	cout << factorial(n) << endl;

	return 0;
}
