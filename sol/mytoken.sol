// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "@openzeppelin/contracts/token/ERC20/ERC20.sol";
import "@openzeppelin/contracts/access/Ownable.sol";
import "@openzeppelin/contracts/utils/Pausable.sol";

contract MyToken is ERC20, Ownable, Pausable {
    uint256 public constant RATE = 100_000_000; // 每 1 ETH = 100,000,000 RDT
    uint256 public constant MIN_ETH = 0.001 ether;

    // 可设置的 ETH 接收地址（提高安全性）
    address public withdrawAddress;

    // 可选：代币最大供应量（防止无限增发）
    uint256 public constant MAX_SUPPLY = 1_000_000_000_000 * 1e18; // 1e12 RDT

    constructor(address initialOwner, address _withdrawAddress)
        ERC20("RCCDemoToken", "RDT")
        Ownable(initialOwner)
    {
        require(_withdrawAddress != address(0), "Invalid withdraw address");
        withdrawAddress = _withdrawAddress;
    }

    // 用户付 ETH 购买代币
    function mint() public payable whenNotPaused {
        require(msg.value >= MIN_ETH, "Not enough ETH sent");

        uint256 tokens = msg.value * RATE;

        // 检查供应上限
        require(totalSupply() + tokens <= MAX_SUPPLY, "Exceeds max supply");

        _mint(msg.sender, tokens);
    }

    // 提现合约余额 ETH 到指定地址
    function withdrawETH() external onlyOwner {
        uint256 balance = address(this).balance;
        require(balance > 0, "No ETH to withdraw");
        payable(withdrawAddress).transfer(balance);
    }

    // Owner 可以修改提现地址
    function setWithdrawAddress(address newAddress) external onlyOwner {
        require(newAddress != address(0), "Invalid address");
        withdrawAddress = newAddress;
    }

    // pause / unpause
    function pause() external onlyOwner { _pause(); }
    function unpause() external onlyOwner { _unpause(); }

    // 自动购买
    receive() external payable {
        mint();
    }
}
