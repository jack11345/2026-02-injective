# Injective Peggy Bridge audit details
- Total Prize Pool: $105,500 in USDC
    - HM awards: up to $96,000 in USDC 
        - If no valid Highs or Mediums are found, the HM pool is $0 
    - QA awards: $4,000 in USDC 
    - Judge awards: $5,000 in USDC 
    - Scout awards: $500 in USDC 
- [Read our guidelines for more details](https://docs.code4rena.com/competitions)
- Starts February 25, 2026 20:00 UTC 
- Ends March 17, 2026 20:00 UTC

### ❗ Important notes for wardens

1. Since this audit includes live/deployed code, **all submissions will be treated as sensitive**:
    - Wardens are encouraged to submit High-risk submissions affecting live code promptly, to ensure timely disclosure of such vulnerabilities to the sponsor and guarantee payout in the case where a sponsor patches a live critical during the audit.
    - Submissions will be hidden from all wardens (SR and non-SR alike) by default, to ensure that no sensitive issues are erroneously shared.
    - If the submissions include findings affecting live code, there will be no post-judging QA phase. This ensures that awards can be distributed in a timely fashion, without compromising the security of the project. (Senior members of C4 staff will review the judges’ decisions per usual.)
    - By default, submissions will not be made public until the report is published.
    - Exception: if the sponsor indicates that no submissions affect live code, then we’ll make submissions visible to all authenticated wardens, and open PJQA to verified wardens per the usual C4 process.
    - [The "live criticals" exception](https://docs.code4rena.com/awarding#the-live-criticals-exception) therefore applies.
1. Judging phase risk adjustments (upgrades/downgrades):
    - High- or Medium-risk submissions downgraded by the judge to Low-risk (QA) will be ineligible for awards.
    - Upgrading a Low-risk finding from a QA report to a Medium- or High-risk finding is not supported.
    - As such, wardens are encouraged to select the appropriate risk level carefully during the submission phase.

## V12 findings 

[V12](https://v12.zellic.io/) is [Zellic](https://zellic.io)'s in-house AI auditing tool. It is the only autonomous Solidity auditor that [reliably finds Highs and Criticals](https://www.zellic.io/blog/introducing-v12/). All issues found by V12 will be judged as out of scope and ineligible for awards.

[V12 findings can be viewed here.](https://github.com/code-423n4/2026-02-injective/blob/main/v12_injective.md)

## Publicly known issues

_Anything included in this section is considered a publicly known issue and is therefore ineligible for awards._

### Mint Limit Fund Loss

The peggy rate limit feature enforces a maximum absolute mint limit over which new deposits cannot make it into Injective from Ethereum and result in lost funds. 

### Permanent Fund Loss Due to Rate Limits

There is a bug in the Injective Peggy bridge's attestation processing logic. When a deposit claim fails validation by exceeding rate limits, the event nonce is permanently consumed and the attestation is marked as Observed but the tokens are never minted to the recipient. This leads to permanent fund freeze with no recovery method.

### Rate Limit ID Update Bug

Price ID is not updated in rate-limit configuration (we're aware and a fix is under way)

### Rate Limit Pre-Existing Mint Amounts

We are aware the creating a rate limit does not consider amounts of existing token deposits and a fix is already made.

### Blacklist DoS

We are aware that blacklisted addresses can block withdrawals unless the blacklist is updated in the peggy module.

### Blacklist / Non-Standard Token Behaviour (i.e. fee-on-transfer)

Blacklist validation is only performed during SendToEth submission. The BuildOutgoingTXBatch function does not revalidate blacklist status when creating batches from the transaction pool. The batch cannot be processed because the transfer might not succeed depending on the asset type (usdt, fee-on-transfer erc20 tokens)

### Coingecko Dependency in Peggo

The Peggo Orchestrator relies exclusively on the CoinGecko API for USD price information, creating a single point of failure. Price-information queries are entirely dependent on the CoinGecko API, causing all withdrawal requests to enter a pending state when API failures occur.

### Code Scope

Please ignore `ResetPeggyModuleState` from the audit as well as this was meant as a helper method for a testnet migration (never expected to be used in prod)

# Overview

The `peggy` module enables the Injective Chain to support a trustless, on-chain bidirectional token bridge. In this system,
holders of ERC-20 tokens on the Ethereum chain can instantaneously convert their ERC-20 tokens to Cosmos-native coins on
the Injective Chain and vice-versa.

This bridge is fully governed by Injective Chain validators.

Peggo is a Go implementation of the Peggy Orchestrator for the Injective Chain.

## Links

- **Previous audits:**  N/A
- **Documentation:** https://docs.injective.network/developers-native/injective/peggy/index
- **Website:** https://injective.com
- **X/Twitter:** https://x.com/injective
  
---

# Scope

### Files in scope

| File   | nSLOC |
| ------ | ----- |
|[peggo/orchestrator/batch_creator.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/batch_creator.go)| 102 ||[peggo/orchestrator/cosmos/client/client.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/cosmos/client/client.go)| 187 |
|[peggo/orchestrator/cosmos/client/context.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/cosmos/client/context.go)| 133 |
|[peggo/orchestrator/cosmos/codec/codec.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/cosmos/codec/codec.go)| 37 |
|[peggo/orchestrator/cosmos/keyring.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/cosmos/keyring.go)| 173 |
|[peggo/orchestrator/cosmos/network.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/cosmos/network.go)| 79 |
|[peggo/orchestrator/cosmos/peggy/broadcast.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/cosmos/peggy/broadcast.go)| 295 |
|[peggo/orchestrator/cosmos/peggy/query.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/cosmos/peggy/query.go)| 227 |
|[peggo/orchestrator/cosmos/tendermint/client.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/cosmos/tendermint/client.go)| 30 |
|[peggo/orchestrator/ethereum/committer/committer.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/ethereum/committer/committer.go)| 98 |
|[peggo/orchestrator/ethereum/committer/eth_committer.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/ethereum/committer/eth_committer.go)| 169 |
|[peggo/orchestrator/ethereum/keystore/keycache.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/ethereum/keystore/keycache.go)| 123 |
|[peggo/orchestrator/ethereum/keystore/keystore.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/ethereum/keystore/keystore.go)| 156 |
|[peggo/orchestrator/ethereum/network.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/ethereum/network.go)| 254 |
|[peggo/orchestrator/ethereum/peggy/message_signatures.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/ethereum/peggy/message_signatures.go)| 113 |
|[peggo/orchestrator/ethereum/peggy/peggy_contract.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/ethereum/peggy/peggy_contract.go)| 119 |
|[peggo/orchestrator/ethereum/peggy/pending_transactions.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/ethereum/peggy/pending_transactions.go)| 91 |
|[peggo/orchestrator/ethereum/peggy/send_to_cosmos.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/ethereum/peggy/send_to_cosmos.go)| 65 |
|[peggo/orchestrator/ethereum/peggy/submit_batch.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/ethereum/peggy/submit_batch.go)| 118 |
|[peggo/orchestrator/ethereum/peggy/utils.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/ethereum/peggy/utils.go)| 75 |
|[peggo/orchestrator/ethereum/peggy/valset_update.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/ethereum/peggy/valset_update.go)| 127 |
|[peggo/orchestrator/ethereum/provider/provider.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/ethereum/provider/provider.go)| 117 |
|[peggo/orchestrator/ethereum/util/contract.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/ethereum/util/contract.go)| 91 |
|[peggo/orchestrator/ethereum/util/noncecache.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/ethereum/util/noncecache.go)| 73 |
|[peggo/orchestrator/ethereum/util/peggy.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/ethereum/util/peggy.go)| 90 |
|[peggo/orchestrator/health_check.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/health_check.go)| 96 |   
|[peggo/orchestrator/loops/const_time_loop.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/loops/const_time_loop.go)| 44 |
|[peggo/orchestrator/loops/paranoid_group.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/loops/paranoid_group.go)| 59 |
|[peggo/orchestrator/oracle.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/oracle.go)| 296 |
|[peggo/orchestrator/orchestrator.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/orchestrator.go)| 104 |  
|[peggo/orchestrator/pricefeed/coingecko.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/pricefeed/coingecko.go)| 144 |
|[peggo/orchestrator/relayer.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/relayer.go)| 374 |
|[peggo/orchestrator/signer.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/signer.go)| 97 |
|[peggo/orchestrator/version/version.go](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/orchestrator/version/version.go)| 29 |
|[injective-chain/modules/peggy/abci.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/abci.go)| 276 |
|[injective-chain/modules/peggy/client/cli/query.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/client/cli/query.go)| 211 |
|[injective-chain/modules/peggy/client/cli/tx.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/client/cli/tx.go)| 369 |
|[injective-chain/modules/peggy/types/abi_json.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/abi_json.go)| 38 |
|[injective-chain/modules/peggy/types/batch.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/batch.go)| 45 |
|[injective-chain/modules/peggy/types/codec.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/codec.go)| 76 |
|[injective-chain/modules/peggy/types/errors.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/errors.go)| 23 |
|[injective-chain/modules/peggy/types/ethereum.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/ethereum.go)| 114 |
|[injective-chain/modules/peggy/types/ethereum_signer.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/ethereum_signer.go)| 61 |
|[injective-chain/modules/peggy/types/events.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/events.go)| 12 |
|[injective-chain/modules/peggy/types/expected_keepers.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/expected_keepers.go)| 49 |
|[injective-chain/modules/peggy/types/genesis.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/genesis.go)| 13 |
|[injective-chain/modules/peggy/types/key.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/key.go)| 149 |
|[injective-chain/modules/peggy/types/msgs.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/msgs.go)| 465 |
|[injective-chain/modules/peggy/types/params.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/params.go)| 297 |
|[injective-chain/modules/peggy/types/params_legacy.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/params_legacy.go)| 58 |
|[injective-chain/modules/peggy/types/rate_limit.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/rate_limit.go)| 112 |
|[injective-chain/modules/peggy/types/types.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/types.go)| 173 |
|[injective-chain/modules/peggy/exported/exported.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/exported/exported.go)| 11 |
|[injective-chain/modules/peggy/migrations/v2/migrate.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/migrations/v2/migrate.go)| 23 |
|[injective-chain/modules/peggy/module.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/module.go)| 125 |
|[peggo/solidity/contracts/InjToken.sol](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/solidity/contracts/InjToken.sol)| 22 |
|[peggo/solidity/contracts/Peggy.sol](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/solidity/contracts/Peggy.sol)| 291 |  
|[peggo/solidity/contracts/PeggySubgraph.sol](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/solidity/contracts/PeggySubgraph.sol)| 27 |
|[injective-chain/modules/peggy/keeper/attestation.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/keeper/attestation.go)| 378 |
|[injective-chain/modules/peggy/keeper/attestation_handler.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/keeper/attestation_handler.go)| 117 |
|[injective-chain/modules/peggy/keeper/batch.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/keeper/batch.go)| 259 |
|[injective-chain/modules/peggy/keeper/cosmos_originated.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/keeper/cosmos_originated.go)| 128 |
|[injective-chain/modules/peggy/keeper/evidence.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/keeper/evidence.go)| 107 |
|[injective-chain/modules/peggy/keeper/genesis.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/keeper/genesis.go)| 167 |
|[injective-chain/modules/peggy/keeper/grpc_query.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/keeper/grpc_query.go)| 357 |
|[injective-chain/modules/peggy/keeper/hooks.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/keeper/hooks.go)| 78 |
|[injective-chain/modules/peggy/keeper/keeper.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/keeper/keeper.go)| 669 |
|[injective-chain/modules/peggy/keeper/migrator.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/keeper/migrator.go)| 24 |
|[injective-chain/modules/peggy/keeper/msg_server.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/keeper/msg_server.go)| 545 |
|[injective-chain/modules/peggy/keeper/pool.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/keeper/pool.go)| 383 |
|[injective-chain/modules/peggy/keeper/rate_limit.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/keeper/rate_limit.go)| 182 |
| **Totals** |**10819**|

*For a machine-readable version, see [scope.txt](https://github.com/code-423n4/2026-02-injective/blob/main/scope.txt)*

### Files out of scope

| File         |
| ------------ |
|[cli/flags/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/cli/flags)|
|[cli/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/cli)|
|[client/docs/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/client/docs)|
|[cmd/injectived/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/cmd/injectived)|
|[cmd/peggo/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/cmd/peggo)|
|[injective-chain/app/ante/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/app/ante)|
|[injective-chain/app/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/app)|
|[injective-chain/client/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/client)|
|[injective-chain/codec/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/codec)|
|[injective-chain/crypto/codec/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/crypto/codec)|
|[injective-chain/crypto/ethsecp256k1/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/crypto/ethsecp256k1)|
|[injective-chain/crypto/hd/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/crypto/hd)|
|[injective-chain/crypto/keyring/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/crypto/keyring)|      
|[injective-chain/crypto/ledger/driver/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/crypto/ledger/driver)|
|[injective-chain/crypto/ledger/hub/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/crypto/ledger/hub)||[injective-chain/crypto/ledger/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/crypto/ledger)|        
|[injective-chain/hyperlane/core/01_interchain_security/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/hyperlane/core/01_interchain_security)|
|[injective-chain/hyperlane/core/02_post_dispatch/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/hyperlane/core/02_post_dispatch)|
|[injective-chain/hyperlane/core/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/hyperlane/core)|      
|[injective-chain/hyperlane/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/hyperlane)|
|[injective-chain/lanes/exchange/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/lanes/exchange)|      
|[injective-chain/lanes/governance/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/lanes/governance)|  
|[injective-chain/lanes/helpers/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/lanes/helpers)|        
|[injective-chain/lanes/oracle/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/lanes/oracle)|
|[injective-chain/lanes/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/lanes)|
|[injective-chain/modules/auction/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/auction)|    
|[injective-chain/modules/downtime-detector/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/downtime-detector)|
|[injective-chain/modules/erc20/client/cli/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/erc20/client/cli)|
|[injective-chain/modules/erc20/exported/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/erc20/exported)|
|[injective-chain/modules/erc20/keeper/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/erc20/keeper)|
|[injective-chain/modules/erc20/module/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/erc20/module)|
|[injective-chain/modules/erc20/types/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/erc20/types)|
|[injective-chain/modules/evm/ante/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/evm/ante)|  
|[injective-chain/modules/evm/client/cli/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/evm/client/cli)|
|[injective-chain/modules/evm/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/evm)|
|[injective-chain/modules/exchange/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/exchange)|  
|[injective-chain/modules/insurance/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/insurance)||[injective-chain/modules/ocr/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/ocr)|
|[injective-chain/modules/oracle/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/oracle)|      
|[injective-chain/modules/peggy/types/attestation.pb.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/attestation.pb.go)|
|[injective-chain/modules/peggy/types/batch.pb.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/batch.pb.go)|
|[injective-chain/modules/peggy/types/ethereum_signer.pb.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/ethereum_signer.pb.go)|
|[injective-chain/modules/peggy/types/events.pb.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/events.pb.go)|
|[injective-chain/modules/peggy/types/genesis.pb.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/genesis.pb.go)|
|[injective-chain/modules/peggy/types/msgs.pb.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/msgs.pb.go)|
|[injective-chain/modules/peggy/types/msgs.pb.gw.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/msgs.pb.gw.go)|
|[injective-chain/modules/peggy/types/params.pb.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/params.pb.go)|
|[injective-chain/modules/peggy/types/pool.pb.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/pool.pb.go)|
|[injective-chain/modules/peggy/types/query.pb.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/query.pb.go)|
|[injective-chain/modules/peggy/types/query.pb.gw.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/query.pb.gw.go)|
|[injective-chain/modules/peggy/types/rate_limit.pb.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/rate_limit.pb.go)|
|[injective-chain/modules/peggy/types/types.pb.go](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/types/types.pb.go)|
|[injective-chain/modules/peggy/testpeggy/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/peggy/testpeggy)|
|[injective-chain/modules/permissions/client/cli/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/permissions/client/cli)|
|[injective-chain/modules/permissions/contract-hook-example/evm/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/permissions/contract-hook-example/evm)|
|[injective-chain/modules/permissions/contract-hook-example/src/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/permissions/contract-hook-example/src)|
|[injective-chain/modules/permissions/exported/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/permissions/exported)|
|[injective-chain/modules/permissions/integration/utils/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/permissions/integration/utils)|
|[injective-chain/modules/permissions/keeper/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/permissions/keeper)|
|[injective-chain/modules/permissions/module/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/permissions/module)|
|[injective-chain/modules/permissions/types/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/permissions/types)|
|[injective-chain/modules/tokenfactory/client/cli/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/tokenfactory/client/cli)|
|[injective-chain/modules/tokenfactory/exported/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/tokenfactory/exported)|
|[injective-chain/modules/tokenfactory/keeper/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/tokenfactory/keeper)|
|[injective-chain/modules/tokenfactory/migrations/v2/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/tokenfactory/migrations/v2)|
|[injective-chain/modules/tokenfactory/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/tokenfactory)|
|[injective-chain/modules/txfees/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/txfees)|      
|[injective-chain/modules/wasmx/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/modules/wasmx)|        
|[injective-chain/server/indexer/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/server/indexer)|      
|[injective-chain/server/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/server)|
|[injective-chain/stream/client/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/stream/client)|        
|[injective-chain/stream/server/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/stream/server)|        
|[injective-chain/stream/test/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/stream/test)|
|[injective-chain/stream/types/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/stream/types)|
|[injective-chain/types/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/types)|
|[injective-chain/version/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/version)|
|[injective-chain/wasmbinding/bindings/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/wasmbinding/bindings)|
|[injective-chain/wasmbinding/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/wasmbinding)|
|[injective-chain/websocket/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/injective-chain/websocket)|
|[interchaintest/circle/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/interchaintest/circle)|
|[interchaintest/foundry/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/interchaintest/foundry)|
|[interchaintest/helpers/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/interchaintest/helpers)|
|[interchaintest/security/wasm-auth-evm-attack/src/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/interchaintest/security/wasm-auth-evm-attack/src)|
|[interchaintest/security/wasm-evm-attack/src/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/interchaintest/security/wasm-evm-attack/src)|
|[interchaintest/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/interchaintest)|
|[peggo/migration/mainnet/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/migration/mainnet)|
|[peggo/solidity/contracts/HashingTest.sol](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/solidity/contracts/HashingTest.sol)|
|[peggo/solidity/contracts/Peggy_Sepolia.sol](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/solidity/contracts/Peggy_Sepolia.sol)|
|[peggo/solidity/contracts/TestERC20.sol](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/solidity/contracts/TestERC20.sol)||[peggo/solidity/contracts/hardhat/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/solidity/contracts/hardhat)|  
|[peggo/solidity/wrappers/HashingTest.sol/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/solidity/wrappers/HashingTest.sol)|
|[peggo/solidity/wrappers/InjToken/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/solidity/wrappers/InjToken)|  
|[peggo/solidity/wrappers/Peggy/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/solidity/wrappers/Peggy)|        
|[peggo/solidity/wrappers/TestERC20.sol/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/solidity/wrappers/TestERC20.sol)|
|[peggo/test/peggo/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/peggo/test/peggo)|
|[scripts/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/scripts)|
|[version/\*\*.\*\*](https://github.com/code-423n4/2026-02-injective/blob/main/version)|
| Totals: 917 |


*For a machine-readable version, see [out_of_scope.txt](https://github.com/code-423n4/2026-02-injective/blob/main/out_of_scope.txt)*

# Additional context

## Areas of concern (where to focus for bugs)

### DoS Attacks

Any exploit resulting in a blocked pipeline (deposits, withdrawals), or any exploit resulting in a chain halt are of utmost importance.

### Fund Loss

Any exploit resulting in fund drain is important provided that the fund loss that is achieved is of a non-negligible amount and not attribute-able to normal truncation of mathematical operations.

## Main invariants

- Only registered validators (orchestrators) can submit ETH claims to the Injective chain
- Anyone can create an outgoing batch on Injective
- Anyone can submit a batch/valset update to Injective

## All trusted roles in the protocol

N/A

## Running tests

### Prerequisites

The codebase requires Golang to be installed alongside the `jq` command line toolkit for properly setting up a genesis configuration for the `injectived` node.

Additionally, the Solidity codebase relies on Python, the `solc-select` package it supports, NodeJS, and `yarn` to properly setup the contracts for compilation.

Versions utilized:

- Go: 1.23.9
- jq: 1.7
- Python: 3.12
- solc-select: N/A
- NodeJS: 24.10.0
- yarn: 1.22.22

### Compilation

In order to compile the `injectived` node, the following instruction must be executed:

```
make install
```

This will automate most of the compilation steps required to compile the project.

Once compilation finishes, the `setup` script must be executed to generate the relevant genesis files for a node to run properly:

```
./setup.sh
```

### Running Tests

Unit tests for the Golang scope of the codebase can be executed as follows:

```
go test -v ./injective-chain-modules/peggy/...
```

The Solidity portion of the codebase does not contain any tests.

### E2E Tests

The End-to-End test suite has an additional dependency on Docker. 

To execute e2e tests, the Docker image must be first created via the following command:

```
make image
```

Once the command has successfully built the Docker image, e2e tests can be executed through:

```
make ictest-peggo
```

## Miscellaneous
Employees of Injective and employees' family members are ineligible to participate in this audit.

Code4rena's rules cannot be overridden by the contents of this README. In case of doubt, please check with C4 staff.
