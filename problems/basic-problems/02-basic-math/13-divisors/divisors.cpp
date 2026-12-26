#include <bits/stdc++.h>
using namespace std;

vector<int> divisors_with_brute_force(int n)
{
	vector<int> divisors;

	for (int i = 1; i <= n; i++)
	{
		if (n % i == 0)
		{
			divisors.emplace_back(i);
		}
	}

	return divisors;
}

vector<int> divisors_with_sqrt(int n)
{
	vector<int> divisors;

	for (int i = 1; i <= sqrt(n); i++)
	{
		if (n % i == 0)
		{
			divisors.emplace_back(i);

			if ((n / i) != i)
			{
				divisors.emplace_back(n / i);
			}
		}
	}

	sort(divisors.begin(), divisors.end());

	return divisors;
}

int main()
{
	int n;
	cout << ">> ";
	cin >> n;

	for (int num : divisors_with_brute_force(n))
	{
		cout << num << " ";
	}
	cout << endl;

	for (int num : divisors_with_sqrt(n))
	{
		cout << num << " ";
	}
	cout << endl;

	return 0;
}
