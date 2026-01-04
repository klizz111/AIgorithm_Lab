#include <iostream>
#include <vector>
#include <fstream>
#include <algorithm>
#include <limits>

using namespace std;

/// @brief 思路: 先对数组进行排序, 然后计算相邻元素之间的差值, 
/// 最大的差值即为最大间隔
/// @return 时间复杂度: O(nlogn), 空间复杂度: O(1)
template <typename T>
T CaculateMaxgap(vector<T> &arr) {
    // 使用快速排序对数组进行排序
    sort(arr.begin(), arr.end());
    // 计算最大间隔
    T max_gap = 0;
    for (int i = 1; i < arr.size(); i++) {
        max_gap = max(max_gap, arr[i] - arr[i - 1]);
    }
    return max_gap;
}

/// @brief 思路: 先找到数组的最大值和最小值, 然后创建n个桶,其中n为数组的长度
/// 将元素分配到桶中, 计算最大间隔
/// @return 时间复杂度: O(n), 空间复杂度: O(n)
template <typename T>
T CaculateMaxgap_(vector<T> &arr) {
    int n = arr.size();
    if (n < 2) return 0;
    
    // 找到最小值和最大值 时间T = n
    T minVal = arr[0], maxVal = arr[0];
    for (int i = 0; i < n; i++) {
        minVal = min(minVal, arr[i]);
        maxVal = max(maxVal, arr[i]);
    }
    
    if (minVal == maxVal) return 0;  // 所有元素相同
    
    // 创建n个桶    
    double bucketSize = double(maxVal - minVal) / n;
    
    vector<T> minBucket(n, numeric_limits<T>::max()); // 初始化为最大值，存储桶中的最小值
    vector<T> maxBucket(n, numeric_limits<T>::lowest()); // 初始化为最小值，存储桶中的最大值
    
    // 将元素分配到桶中 时间T = n
    for (int i = 0; i < n; i++) {
        int idx = min(int((arr[i] - minVal) / bucketSize), n - 1);
        minBucket[idx] = min(minBucket[idx], arr[i]);
        maxBucket[idx] = max(maxBucket[idx], arr[i]);
    }
    
    // 计算最大间隔
    T maxGap = 0;
    T prev = minVal;
    
    for (int i = 0; i < n; i++) {
        if (minBucket[i] == numeric_limits<T>::max()) continue;  // 跳过空桶
        
        maxGap = max(maxGap, minBucket[i] - prev);
        prev = maxBucket[i];
    }
    
    return maxGap;
}

int main() <%
    vector<double> arr;
    int num_of_elements;
    ifstream inFile("input.txt");
    inFile >> num_of_elements;
    for (int i = 0; i < num_of_elements; i++) {
        double temp;
        inFile >> temp;
        arr.push_back(temp);
    }
    inFile.close();
    
    double output = CaculateMaxgap_(arr);
    
    ofstream outFile("output.txt");
    outFile << output;
    outFile.close();
    
    return 0;
%>

void  __attribute__((destructor)) done() {
    cout << "Done" << endl;
}