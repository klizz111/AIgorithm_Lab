#include <fstream>
#include <iostream>
#include <vector>
#include <cassert>
#include <chrono>

// uncomment to show time
#define SHOWTIME

using namespace std;

/// @brief 通过字符串统计页码中的数字
/// @param page_num 
/// @param page_num_statistic_results 
/// @return 时间复杂度: O(n*logn)
void PageNumStatistic(int page_num, vector<int> &page_num_statistic_results) {
    for (auto i = 1; i <= page_num; i++) {
        string num_str = to_string(i);  
        for(auto j = 0; j < num_str.size(); j++) { 
            page_num_statistic_results[num_str[j] - '0']++; 
        }
    }
    return;
}

/// @brief 通过数学方法统计页码中的数字出现次数
/// @param page_num 最大页码
/// @param page_num_statistic_results 存储0-9每个数字出现次数的向量
/// @return 时间复杂度: O(log n)
void PageNumStatistic_(int page_num, vector<int> &page_num_statistic_results) {
    long long base = 1; // 当前位数
    while (base <= page_num) {
        int quotient = page_num / (base * 10); // quotient为当前位数的完整循环次数
        int remainder = page_num % (base * 10); // remainder为当前位数的剩余部分
        for (int digit = 0; digit <= 9; digit++) {
            // 完整循环中数字出现次数
            long long count = quotient * base;
            // 对于所有位数的0，扣减掉前导零贡献
            if (digit == 0)
                count -= base;          
            // 处理剩余部分
            if (digit < remainder / base)
                count += base;
            else if (digit == remainder / base)
                count += remainder % base + 1;
            
            page_num_statistic_results[digit] += count;
        }
        base *= 10;
    }
}

int main() {
    auto f = ifstream("./input.txt");   
    auto page_num = 0;
    auto page_num_statistic_results = vector<int>(10, 0);
    
    f >> page_num;
    assert( page_num >= 1 && page_num <= 10^9);
    
    auto start = chrono::high_resolution_clock::now();
    PageNumStatistic_(page_num, page_num_statistic_results);
    auto end = chrono::high_resolution_clock::now();

    #ifdef SHOWTIME
    cout << "Time: " << chrono::duration_cast<chrono::nanoseconds>(end - start).count() << "ns" << endl;
    #endif

    f.close();
    
    ofstream of("./output.txt");

    for (auto i = 0; i < 10; i++) {
        of << page_num_statistic_results[i] << endl;
        // cout << page_num_statistic_results[i] << endl;
    }

    return 0;
}