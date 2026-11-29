func countConsistent(nums []int) int {
    c:= len(nums)
hit := 0
for i:=0;i<c;i++{
    and :=nums[i]
min :=nums[i]
if and == min {
    hit ++
}
    for j:=i+1;j<c;j++{
        and = and & nums[j]
if nums[j] < min{
    min = nums[j]
}
if and == min{
    hit++
}


    }
}
    return hit
}
