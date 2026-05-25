Arrays:
    initialziing array;
        var int [2]
        arr := [size]int {val1, val2, val3}
        var [2][2] int
        array of size 2 containing integer arrays of size 2
    length: len(name)
    When you want to set something in a nested array
    let's say you have arr := [2][2]int {{1,2}, {3,4}}
    to set arr[0] to another array
    it is arr[0] = [2]int{5,6}

    Looping over:
    for i,value := range arr{}
    same nested syntax for two dimensional arrays


    Pass by value:
    passing array to a function passes copy of the array
    so you mutate a copy of the array and not the actual array itself
    pass a pointer to actually change it
