// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import {Test} from "forge-std/Test.sol";
import {OracleConsumer} from "../src/OracleConsumer.sol";

contract OracleConsumerTest is Test {
    OracleConsumer oracle;
    address owner = address(0x1);
    address submitter1 = address(0x2);
    address attacker = address(0x99);

    function setUp() public {
        vm.prank(owner);
        oracle = new OracleConsumer();
    }

    function test_OwnerCanAddSubmitter() public {
        vm.prank(owner);
        oracle.addSubmitter(submitter1);
        assertTrue(oracle.submitters(submitter1));
    }

    function test_NonOwnerCannotAddSubmitter() public {
        vm.prank(attacker);
        vm.expectRevert(OracleConsumer.NotOwner.selector);
        oracle.addSubmitter(submitter1);
    }

    function test_AuthorisedSubmitterCanSubmit() public {
        vm.prank(owner);
        oracle.addSubmitter(submitter1);

        vm.prank(submitter1);
        oracle.submitPrice("ETH/USD", 3500e8);

        (int256 price, uint256 ts) = oracle.getLatestPrice("ETH/USD");
        assertEq(price, 3500e8);
        assertEq(ts, block.timestamp);
    }

    function test_UnauthorisedSubmitterReverts() public {
        vm.prank(attacker);
        vm.expectRevert(OracleConsumer.NotAuthorisedSubmitter.selector);
        oracle.submitPrice("ETH/USD", 3500e8);
    }

    function test_RejectsEmptyPair() public {
        vm.prank(owner);
        vm.expectRevert(OracleConsumer.EmptyPair.selector);
        oracle.submitPrice("", 100);
    }

    function test_RejectsNonPositivePrice() public {
        vm.prank(owner);
        vm.expectRevert(OracleConsumer.InvalidPrice.selector);
        oracle.submitPrice("ETH/USD", 0);
    }
}
