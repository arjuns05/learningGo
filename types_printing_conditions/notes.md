Compiling:
    go run file.go, will compile and execute
    go build file.go, will build an executable 

datatypes are typical, 
Declaration: 
    var name type  
    eg: var x int8 

Initializing:
    x= 8 

Implicit Creation: 
    x := 8 
    will assign a default type

fmt:
    Println, no formatting adds a /n at the end 
    Printf, formatting, %s (string), %v (value), %T (type)
    Sprintf, returns a string with the formatting as above 


Arithmetic:
    basic ideas 
    on different types:
    on arithmetic, need to have same types on both sides, so adding a uint8 with an int won't work
    convert smaller type to larger type
    Division:
        /: will do integer divison on ints, so Math.floor of the division
        to get the floats, convert both operands to floats
    doing string() on an int will give string corr. to that ascii value
    using Sprint will get the string of that number
    
    String value to integer:
    use strconv package
    strconv.Atoi(string), returns int, err (note two values)
    strconv.ParseInt(string, base, number_of_bits), base is usually 10, bits will usually be zero, defaults to int64, in base 2 will return the number in decimal

imports:
import (
    "p1"
    "p2"
    etc...
)


math functions:
    math.Min(a,b) --> returns minimum, note capitlaization of the M
    math.Round(a) --> rounds down


conditions:
    need same type on both side 
    logical: ||, &&, !

switch:
    automatically breaks when first case is finished
    no need to switch on a certain variable, you can switch on conditions, becomes if else block 
    to follow through with other cases, just write fallthrough in each case where you want fall through


loops:
    no while, use a for with condition 
    looping over a string:
        str[0], you can access it, but you can't set it to some var 
        we get integer represetnation of the char when you do that 
        strings are slices of bytes
        when you access an index of a string you get a byte/uint8 type back
        so to get character you convert it to a string
        you don't reallt want to get bytes
        ascii uses bytes for encoding, utf-8 expands on this, uses 4 bytes