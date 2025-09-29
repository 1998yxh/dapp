// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.10;

contract Counter {
    uint256 private count;

    constructor(){

    }

    function increment() public {
        count += 1;
    }

    function decrement() public {
        require(count > 0, "Counter: cannot decrement below zero");
        count -= 1;
    }

    function getCount() public view returns (uint256) {
        return count;
    }
}

//abigen --bin=Counter_sol_Counter.bin --abi=Counter_sol_Counter.abi --pkg=store --out=counter.go



