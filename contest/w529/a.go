func countDominantElements(nums []int) int {
    var a,hit int
    a = len(nums)
    if a <= 2{
        if a == 2{
            if nums[0] == nums[1]{
                return 2
            }
        }
        return 1
    }
    for i:=0; i<a; i++{
        if i == 0{
            if nums[i] >= nums[i+1]{
                hit ++
            } 
        }else if i == a-1{
            if nums[i] >= nums[i-1]{
                hit ++
            }
        }else{
            if (nums[i]*2 >= (nums[i+1] + nums[i-1])){
                hit++
            }
        }
    }
    return hit
}
