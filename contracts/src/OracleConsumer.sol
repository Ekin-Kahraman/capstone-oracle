// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

contract OracleConsumer {
    struct PriceEntry {
        int256 price;
        uint256 timestamp;
        address submitter;
    }

    // pair (string) => latest price entry
    mapping(string => PriceEntry) public latestPrices;

    // history of all entries for each pair
    mapping(string => PriceEntry[]) public priceHistory;

    // authorised submitters
    mapping(address => bool) public submitters;

    address public owner;

    event PriceSubmitted(string indexed pair, int256 price, uint256 timestamp, address indexed submitter);

    event SubmitterAdded(address indexed submitter);
    event SubmitterRemoved(address indexed submitter);

    error NotOwner();
    error NotAuthorisedSubmitter();
    error InvalidPrice();
    error EmptyPair();

    constructor() {
        owner = msg.sender;
        submitters[msg.sender] = true;
    }

    modifier onlyOwner() {
        if (msg.sender != owner) revert NotOwner();
        _;
    }

    modifier onlySubmitter() {
        if (!submitters[msg.sender]) revert NotAuthorisedSubmitter();
        _;
    }

    function addSubmitter(address submitter) external onlyOwner {
        submitters[submitter] = true;
        emit SubmitterAdded(submitter);
    }

    function removeSubmitter(address submitter) external onlyOwner {
        submitters[submitter] = false;
        emit SubmitterRemoved(submitter);
    }

    function submitPrice(string calldata pair, int256 price) external onlySubmitter {
        if (bytes(pair).length == 0) revert EmptyPair();
        if (price <= 0) revert InvalidPrice();

        PriceEntry memory entry = PriceEntry({price: price, timestamp: block.timestamp, submitter: msg.sender});

        latestPrices[pair] = entry;
        priceHistory[pair].push(entry);

        emit PriceSubmitted(pair, price, block.timestamp, msg.sender);
    }

    function getLatestPrice(string calldata pair) external view returns (int256, uint256) {
        PriceEntry memory entry = latestPrices[pair];
        return (entry.price, entry.timestamp);
    }

    function getHistoryLength(string calldata pair) external view returns (uint256) {
        return priceHistory[pair].length;
    }
}
