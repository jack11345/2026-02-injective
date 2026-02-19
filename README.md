# Injective Peggy Bridge audit details
- Total Prize Pool: $105,500 in USDC
    - HM awards: up to $96,000 in USDC 
        - If no valid Highs or Mediums are found, the HM pool is $0 
    - QA awards: $4,000 in USDC 
    - Judge awards: $5,000 in USDC 
    - Scout awards: $500 in USDC 
- [Read our guidelines for more details](https://docs.code4rena.com/competitions)
- Starts February 24, 2026 20:00 UTC 
- Ends March 16, 2026 20:00 UTC

### ❗ Important notes for wardens
(🐺 C4 staff: delete the PoC requirement section if not applicable - i.e. for non-Solidity/EVM audits.)
1. Since this audit includes live/deployed code, **all submissions will be treated as sensitive**:
    - Wardens are encouraged to submit High-risk submissions affecting live code promptly, to ensure timely disclosure of such vulnerabilities to the sponsor and guarantee payout in the case where a sponsor patches a live critical during the audit.
    - Submissions will be hidden from all wardens (SR and non-SR alike) by default, to ensure that no sensitive issues are erroneously shared.
    - If the submissions include findings affecting live code, there will be no post-judging QA phase. This ensures that awards can be distributed in a timely fashion, without compromising the security of the project. (Senior members of C4 staff will review the judges’ decisions per usual.)
    - By default, submissions will not be made public until the report is published.
    - Exception: if the sponsor indicates that no submissions affect live code, then we’ll make submissions visible to all authenticated wardens, and open PJQA to verified wardens per the usual C4 process.
    - [The "live criticals" exception](https://docs.code4rena.com/awarding#the-live-criticals-exception) therefore applies.
1. A coded, runnable PoC is required for all High/Medium submissions to this audit. 
    - This repo includes a basic template to run the test suite.
    - PoCs must use the test suite provided in this repo.
    - Your submission will be marked as Insufficient if the POC is not runnable and working with the provided test suite.
    - Exception: PoC is optional (though recommended) for wardens with signal ≥ 0.4.
1. Judging phase risk adjustments (upgrades/downgrades):
    - High- or Medium-risk submissions downgraded by the judge to Low-risk (QA) will be ineligible for awards.
    - Upgrading a Low-risk finding from a QA report to a Medium- or High-risk finding is not supported.
    - As such, wardens are encouraged to select the appropriate risk level carefully during the submission phase.

## V12 findings 

[V12](https://v12.zellic.io/) is [Zellic](https://zellic.io)'s in-house AI auditing tool. It is the only autonomous Solidity auditor that [reliably finds Highs and Criticals](https://www.zellic.io/blog/introducing-v12/). All issues found by V12 will be judged as out of scope and ineligible for awards.

V12 findings will typically be posted in this section within the first two days of the competition.  

## Publicly known issues

_Anything included in this section is considered a publicly known issue and is therefore ineligible for awards._

1. The peggy rate limit feature enforces a maximum absolute mint limit over which new deposits cannot make it into Injective from Ethereum and result in lost funds. 

2. We are aware that blacklisted addresses can block withdrawals unless the blacklist is updated in the peggy module

✅ SCOUTS: Please format the response above 👆 so its not a wall of text and its readable.

# Overview

[ ⭐️ SPONSORS: add info here ]

## Links

- **Previous audits:**  Cannot share as these are not public URLs
  - ✅ SCOUTS: If there are multiple report links, please format them in a list.
- **Documentation:** https://docs.injective.network/developers-native/injective/peggy/index
- **Website:** https://injective.com
- **X/Twitter:** https://x.com/injective
  
---

# Scope

[ ✅ SCOUTS: add scoping and technical details here ]

### Files in scope
- ✅ This should be completed using the `metrics.md` file
- ✅ Last row of the table should be Total: SLOC
- ✅ SCOUTS: Have the sponsor review and and confirm in text the details in the section titled "Scoping Q amp; A"

*For sponsors that don't use the scoping tool: list all files in scope in the table below (along with hyperlinks) -- and feel free to add notes to emphasize areas of focus.*

| Contract | SLOC | Purpose | Libraries used |  
| ----------- | ----------- | ----------- | ----------- |
| [contracts/folder/sample.sol](https://github.com/code-423n4/repo-name/blob/contracts/folder/sample.sol) | 123 | This contract does XYZ | [`@openzeppelin/*`](https://openzeppelin.com/contracts/) |

### Files out of scope
✅ SCOUTS: List files/directories out of scope

# Additional context

## Areas of concern (where to focus for bugs)
- any exploit resulting in a blocked pipeline (deposits, withdrwals)
- any exploit resulting in funds drain
- any exploit resulting in a chain halt

✅ SCOUTS: Please format the response above 👆 so its not a wall of text and its readable.

## Main invariants

- only registered validators (orchestrators) can submit eth claims to the Injective chain
- anyone can create an outgoing batch on Injective
- anyone can submit a batch/valset update to Injective

✅ SCOUTS: Please format the response above 👆 so its not a wall of text and its readable.

## All trusted roles in the protocol

N/A

✅ SCOUTS: Please format the response above 👆 using the template below👇

| Role                                | Description                       |
| --------------------------------------- | ---------------------------- |
| Owner                          | Has superpowers                |
| Administrator                             | Can change fees                       |

✅ SCOUTS: Please format the response above 👆 so its not a wall of text and its readable.

## Running tests

1. from the root dir: make install
2, for unit tests: go test -v ./injective-chain/modules/peggy/...
3. for e2e test: `make image` and `make ictest-peggo` 

✅ SCOUTS: Please format the response above 👆 using the template below👇

```bash
git clone https://github.com/code-423n4/2023-08-arbitrum
git submodule update --init --recursive
cd governance
foundryup
make install
make build
make sc-election-test
```
To run code coverage
```bash
make coverage
```

✅ SCOUTS: Add a screenshot of your terminal showing the test coverage

## Miscellaneous
Employees of Injective Foundation and employees' family members are ineligible to participate in this audit.

Code4rena's rules cannot be overridden by the contents of this README. In case of doubt, please check with C4 staff.

# Scope

*See [scope.txt](https://github.com/code-423n4/2026-02-injective/blob/main/scope.txt)*

### Files in scope


| File   | Logic Contracts | Interfaces | nSLOC | Purpose | Libraries used |
| ------ | --------------- | ---------- | ----- | -----   | ------------ |
| /peggo/orchestrator/batch_creator.go | ****| **** | 102 | ||
| /peggo/orchestrator/cosmos/client/client.go | ****| **** | 187 | ||
| /peggo/orchestrator/cosmos/client/context.go | ****| **** | 133 | ||
| /peggo/orchestrator/cosmos/codec/codec.go | ****| **** | 37 | ||
| /peggo/orchestrator/cosmos/keyring.go | ****| **** | 173 | ||
| /peggo/orchestrator/cosmos/network.go | ****| **** | 79 | ||
| /peggo/orchestrator/cosmos/peggy/broadcast.go | ****| **** | 295 | ||
| /peggo/orchestrator/cosmos/peggy/query.go | ****| **** | 227 | ||
| /peggo/orchestrator/cosmos/tendermint/client.go | ****| **** | 30 | ||
| /peggo/orchestrator/ethereum/committer/committer.go | ****| **** | 98 | ||
| /peggo/orchestrator/ethereum/committer/eth_committer.go | ****| **** | 169 | ||
| /peggo/orchestrator/ethereum/keystore/keycache.go | ****| **** | 123 | ||
| /peggo/orchestrator/ethereum/keystore/keystore.go | ****| **** | 156 | ||
| /peggo/orchestrator/ethereum/network.go | ****| **** | 254 | ||
| /peggo/orchestrator/ethereum/peggy/message_signatures.go | ****| **** | 113 | ||
| /peggo/orchestrator/ethereum/peggy/peggy_contract.go | ****| **** | 119 | ||
| /peggo/orchestrator/ethereum/peggy/pending_transactions.go | ****| **** | 91 | ||
| /peggo/orchestrator/ethereum/peggy/send_to_cosmos.go | ****| **** | 65 | ||
| /peggo/orchestrator/ethereum/peggy/submit_batch.go | ****| **** | 118 | ||
| /peggo/orchestrator/ethereum/peggy/utils.go | ****| **** | 75 | ||
| /peggo/orchestrator/ethereum/peggy/valset_update.go | ****| **** | 127 | ||
| /peggo/orchestrator/ethereum/provider/provider.go | ****| **** | 117 | ||
| /peggo/orchestrator/ethereum/util/contract.go | ****| **** | 91 | ||
| /peggo/orchestrator/ethereum/util/noncecache.go | ****| **** | 73 | ||
| /peggo/orchestrator/ethereum/util/peggy.go | ****| **** | 90 | ||
| /peggo/orchestrator/health_check.go | ****| **** | 96 | ||
| /peggo/orchestrator/loops/const_time_loop.go | ****| **** | 44 | ||
| /peggo/orchestrator/loops/paranoid_group.go | ****| **** | 59 | ||
| /peggo/orchestrator/oracle.go | ****| **** | 296 | ||
| /peggo/orchestrator/orchestrator.go | ****| **** | 104 | ||
| /peggo/orchestrator/pricefeed/coingecko.go | ****| **** | 144 | ||
| /peggo/orchestrator/relayer.go | ****| **** | 374 | ||
| /peggo/orchestrator/signer.go | ****| **** | 97 | ||
| /peggo/orchestrator/version/version.go | ****| **** | 29 | ||
| /injective-chain/modules/peggy/abci.go | ****| **** | 276 | ||
| /injective-chain/modules/peggy/client/cli/query.go | ****| **** | 211 | ||
| /injective-chain/modules/peggy/client/cli/tx.go | ****| **** | 369 | ||
| /injective-chain/modules/peggy/types/abi_json.go | ****| **** | 38 | ||
| /injective-chain/modules/peggy/types/attestation.pb.go | ****| **** | 691 | ||
| /injective-chain/modules/peggy/types/batch.go | ****| **** | 45 | ||
| /injective-chain/modules/peggy/types/batch.pb.go | ****| **** | 833 | ||
| /injective-chain/modules/peggy/types/codec.go | ****| **** | 76 | ||
| /injective-chain/modules/peggy/types/errors.go | ****| **** | 23 | ||
| /injective-chain/modules/peggy/types/ethereum.go | ****| **** | 114 | ||
| /injective-chain/modules/peggy/types/ethereum_signer.go | ****| **** | 61 | ||
| /injective-chain/modules/peggy/types/ethereum_signer.pb.go | ****| **** | 56 | ||
| /injective-chain/modules/peggy/types/events.go | ****| **** | 12 | ||
| /injective-chain/modules/peggy/types/events.pb.go | ****| **** | 6611 | ||
| /injective-chain/modules/peggy/types/expected_keepers.go | ****| **** | 49 | ||
| /injective-chain/modules/peggy/types/genesis.go | ****| **** | 13 | ||
| /injective-chain/modules/peggy/types/genesis.pb.go | ****| **** | 1126 | ||
| /injective-chain/modules/peggy/types/key.go | ****| **** | 149 | ||
| /injective-chain/modules/peggy/types/msgs.go | ****| **** | 465 | ||
| /injective-chain/modules/peggy/types/msgs.pb.go | ****| **** | 7938 | ||
| /injective-chain/modules/peggy/types/msgs.pb.gw.go | ****| **** | 782 | ||
| /injective-chain/modules/peggy/types/params.go | ****| **** | 297 | ||
| /injective-chain/modules/peggy/types/params.pb.go | ****| **** | 1282 | ||
| /injective-chain/modules/peggy/types/params_legacy.go | ****| **** | 58 | ||
| /injective-chain/modules/peggy/types/pool.pb.go | ****| **** | 563 | ||
| /injective-chain/modules/peggy/types/query.pb.go | ****| **** | 7920 | ||
| /injective-chain/modules/peggy/types/query.pb.gw.go | ****| **** | 1363 | ||
| /injective-chain/modules/peggy/types/rate_limit.go | ****| **** | 112 | ||
| /injective-chain/modules/peggy/types/rate_limit.pb.go | ****| **** | 816 | ||
| /injective-chain/modules/peggy/types/types.go | ****| **** | 173 | ||
| /injective-chain/modules/peggy/types/types.pb.go | ****| **** | 1254 | ||
| /injective-chain/modules/peggy/exported/exported.go | ****| **** | 11 | ||
| /injective-chain/modules/peggy/migrations/v2/migrate.go | ****| **** | 23 | ||
| /injective-chain/modules/peggy/module.go | ****| **** | 125 | ||
| /peggo/solidity/contracts/HashingTest.sol | 1| **** | 48 | ||
| /peggo/solidity/contracts/InjToken.sol | 1| **** | 22 | ||
| /peggo/solidity/contracts/Peggy.sol | 1| **** | 291 | ||
| /peggo/solidity/contracts/PeggySubgraph.sol | 1| **** | 27 | ||
| /peggo/solidity/contracts/Peggy_Sepolia.sol | 1| **** | 274 | ||
| /peggo/solidity/contracts/TestERC20.sol | 1| **** | 12 | ||
| /peggo/solidity/contracts/hardhat/console.sol | 1| **** | 1149 | ||
| /injective-chain/modules/peggy/keeper/attestation.go | ****| **** | 378 | ||
| /injective-chain/modules/peggy/keeper/attestation_handler.go | ****| **** | 117 | ||
| /injective-chain/modules/peggy/keeper/batch.go | ****| **** | 259 | ||
| /injective-chain/modules/peggy/keeper/cosmos_originated.go | ****| **** | 128 | ||
| /injective-chain/modules/peggy/keeper/evidence.go | ****| **** | 107 | ||
| /injective-chain/modules/peggy/keeper/genesis.go | ****| **** | 167 | ||
| /injective-chain/modules/peggy/keeper/grpc_query.go | ****| **** | 357 | ||
| /injective-chain/modules/peggy/keeper/hooks.go | ****| **** | 78 | ||
| /injective-chain/modules/peggy/keeper/keeper.go | ****| **** | 669 | ||
| /injective-chain/modules/peggy/keeper/migrator.go | ****| **** | 24 | ||
| /injective-chain/modules/peggy/keeper/msg_server.go | ****| **** | 545 | ||
| /injective-chain/modules/peggy/keeper/pool.go | ****| **** | 383 | ||
| /injective-chain/modules/peggy/keeper/rate_limit.go | ****| **** | 182 | ||
| **Totals** | **7** | **** | **43537** | | |

### Files out of scope

*See [out_of_scope.txt](https://github.com/code-423n4/2026-02-injective/blob/main/out_of_scope.txt)*

| File         |
| ------------ |
| ./cli/flags/flags.go |
| ./cli/parsers.go |
| ./cli/query.go |
| ./cli/root.go |
| ./cli/tx.go |
| ./client/docs/embed.go |
| ./cmd/injectived/cmd_devnetify.go |
| ./cmd/injectived/cmd_indexer.go |
| ./cmd/injectived/config/cli/client.go |
| ./cmd/injectived/config/cli/toml.go |
| ./cmd/injectived/config/config.go |
| ./cmd/injectived/config/config_evm.go |
| ./cmd/injectived/config/config_websocket.go |
| ./cmd/injectived/config/toml.go |
| ./cmd/injectived/flags.go |
| ./cmd/injectived/genaccounts.go |
| ./cmd/injectived/main.go |
| ./cmd/injectived/root.go |
| ./cmd/injectived/start.go |
| ./cmd/injectived/util.go |
| ./cmd/peggo/keys.go |
| ./cmd/peggo/main.go |
| ./cmd/peggo/metrics.go |
| ./cmd/peggo/options.go |
| ./cmd/peggo/orchestrator.go |
| ./cmd/peggo/query.go |
| ./cmd/peggo/tx.go |
| ./cmd/peggo/util.go |
| ./injective-chain/app/ante/ante.go |
| ./injective-chain/app/ante/authz_limiter.go |
| ./injective-chain/app/ante/doc.go |
| ./injective-chain/app/ante/eip712.go |
| ./injective-chain/app/ante/eip712_cosmos.go |
| ./injective-chain/app/ante/fee.go |
| ./injective-chain/app/ante/sig_verification.go |
| ./injective-chain/app/ante/typeddata/typed_data.go |
| ./injective-chain/app/app.go |
| ./injective-chain/app/app_devnet.go |
| ./injective-chain/app/blacklist.go |
| ./injective-chain/app/cmt_abci.go |
| ./injective-chain/app/encoding.go |
| ./injective-chain/app/eth_signer_adapter.go |
| ./injective-chain/app/export.go |
| ./injective-chain/app/test_helpers.go |
| ./injective-chain/app/upgrade.go |
| ./injective-chain/app/upgrades/constants.go |
| ./injective-chain/app/upgrades/upgrade_utils.go |
| ./injective-chain/app/upgrades/v1.18.0/upgrade.go |
| ./injective-chain/app/upgrades/v1.18.0-beta/upgrade.go |
| ./injective-chain/app/upgrades/v1.18.0-beta.2/upgrade.go |
| ./injective-chain/app/wasmconfig.go |
| ./injective-chain/client/config.go |
| ./injective-chain/client/export.go |
| ./injective-chain/client/import.go |
| ./injective-chain/client/keys/add.go |
| ./injective-chain/client/keys/utils.go |
| ./injective-chain/client/keys.go |
| ./injective-chain/client/keys_add.go |
| ./injective-chain/codec/codec.go |
| ./injective-chain/codec/types/types.go |
| ./injective-chain/crypto/codec/amino.go |
| ./injective-chain/crypto/codec/proto.go |
| ./injective-chain/crypto/ethsecp256k1/ethsecp256k1.go |
| ./injective-chain/crypto/ethsecp256k1/keys.pb.go |
| ./injective-chain/crypto/hd/algorithm.go |
| ./injective-chain/crypto/hd/hd_path.go |
| ./injective-chain/crypto/keyring/ledger.go |
| ./injective-chain/crypto/keyring/options.go |
| ./injective-chain/crypto/ledger/driver/driver.go |
| ./injective-chain/crypto/ledger/hub/hub.go |
| ./injective-chain/crypto/ledger/types.go |
| ./injective-chain/crypto/ledger/wallet/wallet.go |
| ./injective-chain/hyperlane/core/01_interchain_security/test_utils.go |
| ./injective-chain/hyperlane/core/02_post_dispatch/test_utils.go |
| ./injective-chain/hyperlane/core/test_utils.go |
| ./injective-chain/hyperlane/flags.go |
| ./injective-chain/hyperlane/testutils/mock.go |
| ./injective-chain/hyperlane/testutils/testing_context.go |
| ./injective-chain/hyperlane/testutils/utils.go |
| ./injective-chain/hyperlane/warp/test_utils.go |
| ./injective-chain/lanes/exchange/lane.go |
| ./injective-chain/lanes/exchange/priority.go |
| ./injective-chain/lanes/governance/lane.go |
| ./injective-chain/lanes/helpers/test_helpers.go |
| ./injective-chain/lanes/helpers/utils.go |
| ./injective-chain/lanes/oracle/lane.go |
| ./injective-chain/lanes/utils.go |
| ./injective-chain/modules/auction/abci.go |
| ./injective-chain/modules/auction/client/cli/query.go |
| ./injective-chain/modules/auction/client/cli/tx.go |
| ./injective-chain/modules/auction/exported/exported.go |
| ./injective-chain/modules/auction/genesis.go |
| ./injective-chain/modules/auction/keeper/auction.go |
| ./injective-chain/modules/auction/keeper/bid.go |
| ./injective-chain/modules/auction/keeper/grpc_query.go |
| ./injective-chain/modules/auction/keeper/keeper.go |
| ./injective-chain/modules/auction/keeper/migrator.go |
| ./injective-chain/modules/auction/keeper/msg_server.go |
| ./injective-chain/modules/auction/keeper/params.go |
| ./injective-chain/modules/auction/migrations/v2/migrate.go |
| ./injective-chain/modules/auction/module.go |
| ./injective-chain/modules/auction/proposal_handler.go |
| ./injective-chain/modules/auction/types/auction.pb.go |
| ./injective-chain/modules/auction/types/codec.go |
| ./injective-chain/modules/auction/types/errors.go |
| ./injective-chain/modules/auction/types/expected_keepers.go |
| ./injective-chain/modules/auction/types/genesis.go |
| ./injective-chain/modules/auction/types/genesis.pb.go |
| ./injective-chain/modules/auction/types/key.go |
| ./injective-chain/modules/auction/types/msgs.go |
| ./injective-chain/modules/auction/types/params.go |
| ./injective-chain/modules/auction/types/paramset.go |
| ./injective-chain/modules/auction/types/query.pb.go |
| ./injective-chain/modules/auction/types/query.pb.gw.go |
| ./injective-chain/modules/auction/types/tx.pb.go |
| ./injective-chain/modules/downtime-detector/abci.go |
| ./injective-chain/modules/downtime-detector/client/cli/query.go |
| ./injective-chain/modules/downtime-detector/client/grpc/grpc_query.go |
| ./injective-chain/modules/downtime-detector/client/query_proto_wrap.go |
| ./injective-chain/modules/downtime-detector/genesis.go |
| ./injective-chain/modules/downtime-detector/keeper.go |
| ./injective-chain/modules/downtime-detector/module/module.go |
| ./injective-chain/modules/downtime-detector/query.go |
| ./injective-chain/modules/downtime-detector/store.go |
| ./injective-chain/modules/downtime-detector/types/codec.go |
| ./injective-chain/modules/downtime-detector/types/constants.go |
| ./injective-chain/modules/downtime-detector/types/downtime_duration.go |
| ./injective-chain/modules/downtime-detector/types/downtime_duration.pb.go |
| ./injective-chain/modules/downtime-detector/types/genesis.go |
| ./injective-chain/modules/downtime-detector/types/genesis.pb.go |
| ./injective-chain/modules/downtime-detector/types/keys.go |
| ./injective-chain/modules/downtime-detector/types/query.pb.go |
| ./injective-chain/modules/downtime-detector/types/query.pb.gw.go |
| ./injective-chain/modules/erc20/client/cli/query.go |
| ./injective-chain/modules/erc20/client/cli/tx.go |
| ./injective-chain/modules/erc20/exported/exported.go |
| ./injective-chain/modules/erc20/keeper/genesis.go |
| ./injective-chain/modules/erc20/keeper/grpc_query.go |
| ./injective-chain/modules/erc20/keeper/keeper.go |
| ./injective-chain/modules/erc20/keeper/keys.go |
| ./injective-chain/modules/erc20/keeper/mint_burn.go |
| ./injective-chain/modules/erc20/keeper/msg_server.go |
| ./injective-chain/modules/erc20/keeper/params.go |
| ./injective-chain/modules/erc20/keeper/token_pair.go |
| ./injective-chain/modules/erc20/module/module.go |
| ./injective-chain/modules/erc20/types/codec.go |
| ./injective-chain/modules/erc20/types/erc20.pb.go |
| ./injective-chain/modules/erc20/types/errors.go |
| ./injective-chain/modules/erc20/types/events.pb.go |
| ./injective-chain/modules/erc20/types/expected_keepers.go |
| ./injective-chain/modules/erc20/types/genesis.go |
| ./injective-chain/modules/erc20/types/genesis.pb.go |
| ./injective-chain/modules/erc20/types/msgs.go |
| ./injective-chain/modules/erc20/types/params.go |
| ./injective-chain/modules/erc20/types/params.pb.go |
| ./injective-chain/modules/erc20/types/query.pb.go |
| ./injective-chain/modules/erc20/types/query.pb.gw.go |
| ./injective-chain/modules/erc20/types/tx.pb.go |
| ./injective-chain/modules/erc20/types/types.go |
| ./injective-chain/modules/evm/ante/eth_ante.go |
| ./injective-chain/modules/evm/client/cli/query.go |
| ./injective-chain/modules/evm/client/cli/tx.go |
| ./injective-chain/modules/evm/client/cli/utils.go |
| ./injective-chain/modules/evm/genesis.go |
| ./injective-chain/modules/evm/hooks/permissions_hook.abigen.go |
| ./injective-chain/modules/evm/keeper/abci.go |
| ./injective-chain/modules/evm/keeper/bloom.go |
| ./injective-chain/modules/evm/keeper/config.go |
| ./injective-chain/modules/evm/keeper/gas.go |
| ./injective-chain/modules/evm/keeper/grpc_query.go |
| ./injective-chain/modules/evm/keeper/keeper.go |
| ./injective-chain/modules/evm/keeper/keeper_firehose.go |
| ./injective-chain/modules/evm/keeper/msg_server.go |
| ./injective-chain/modules/evm/keeper/params.go |
| ./injective-chain/modules/evm/keeper/state_transition.go |
| ./injective-chain/modules/evm/keeper/statedb.go |
| ./injective-chain/modules/evm/keeper/utils.go |
| ./injective-chain/modules/evm/module.go |
| ./injective-chain/modules/evm/precompiles/bank/bank.go |
| ./injective-chain/modules/evm/precompiles/bank/doc.go |
| ./injective-chain/modules/evm/precompiles/bank/testdata/MaliciousERC20.sol |
| ./injective-chain/modules/evm/precompiles/bindings/cosmos/lib/cosmos_types.abigen.go |
| ./injective-chain/modules/evm/precompiles/bindings/cosmos/precompile/bank/fixed_supply_bank_erc20.abigen.go |
| ./injective-chain/modules/evm/precompiles/bindings/cosmos/precompile/bank/i_bank_module.abigen.go |
| ./injective-chain/modules/evm/precompiles/bindings/cosmos/precompile/bank/mint_burn_bank_erc20.abigen.go |
| ./injective-chain/modules/evm/precompiles/bindings/cosmos/precompile/bank/test/fixed_supply_bank_erc20_infinite_gas.abigen.go |
| ./injective-chain/modules/evm/precompiles/bindings/cosmos/precompile/exchange/i_exchange_module.abigen.go |
| ./injective-chain/modules/evm/precompiles/bindings/cosmos/precompile/exchange/test/exchange_proxy.abigen.go |
| ./injective-chain/modules/evm/precompiles/bindings/cosmos/precompile/exchange/test/exchange_test.abigen.go |
| ./injective-chain/modules/evm/precompiles/bindings/cosmos/precompile/exchange/test/panicing/Panicing.abi.go |
| ./injective-chain/modules/evm/precompiles/bindings/cosmos/precompile/exchange/test/panicing/Panicing.sol |
| ./injective-chain/modules/evm/precompiles/bindings/cosmos/precompile/exchange/test/panicing/generate.go |
| ./injective-chain/modules/evm/precompiles/bindings/cosmos/precompile/staking/i_staking_module.abigen.go |
| ./injective-chain/modules/evm/precompiles/bindings/cosmos/precompile/staking/test/staking_test.abigen.go |
| ./injective-chain/modules/evm/precompiles/exchange/exchange.go |
| ./injective-chain/modules/evm/precompiles/exchange/types.go |
| ./injective-chain/modules/evm/precompiles/interface.go |
| ./injective-chain/modules/evm/precompiles/staking/staking.go |
| ./injective-chain/modules/evm/precompiles/types/revert_error.go |
| ./injective-chain/modules/evm/precompiles/types/types.go |
| ./injective-chain/modules/evm/rpc/apis.go |
| ./injective-chain/modules/evm/rpc/backend/account_info.go |
| ./injective-chain/modules/evm/rpc/backend/backend.go |
| ./injective-chain/modules/evm/rpc/backend/blocks.go |
| ./injective-chain/modules/evm/rpc/backend/call_tx.go |
| ./injective-chain/modules/evm/rpc/backend/chain_info.go |
| ./injective-chain/modules/evm/rpc/backend/filters.go |
| ./injective-chain/modules/evm/rpc/backend/mocks/client.go |
| ./injective-chain/modules/evm/rpc/backend/mocks/evm_query_client.go |
| ./injective-chain/modules/evm/rpc/backend/mocks_gen.go |
| ./injective-chain/modules/evm/rpc/backend/node_info.go |
| ./injective-chain/modules/evm/rpc/backend/sign_tx.go |
| ./injective-chain/modules/evm/rpc/backend/storage_range.go |
| ./injective-chain/modules/evm/rpc/backend/tracing.go |
| ./injective-chain/modules/evm/rpc/backend/tx_info.go |
| ./injective-chain/modules/evm/rpc/backend/utils.go |
| ./injective-chain/modules/evm/rpc/ethereum/pubsub/pubsub.go |
| ./injective-chain/modules/evm/rpc/namespaces/ethereum/debug/api.go |
| ./injective-chain/modules/evm/rpc/namespaces/ethereum/debug/trace.go |
| ./injective-chain/modules/evm/rpc/namespaces/ethereum/debug/trace_fallback.go |
| ./injective-chain/modules/evm/rpc/namespaces/ethereum/debug/utils.go |
| ./injective-chain/modules/evm/rpc/namespaces/ethereum/eth/api.go |
| ./injective-chain/modules/evm/rpc/namespaces/ethereum/eth/filters/api.go |
| ./injective-chain/modules/evm/rpc/namespaces/ethereum/eth/filters/filters.go |
| ./injective-chain/modules/evm/rpc/namespaces/ethereum/eth/filters/utils.go |
| ./injective-chain/modules/evm/rpc/namespaces/ethereum/inj/api.go |
| ./injective-chain/modules/evm/rpc/namespaces/ethereum/miner/api.go |
| ./injective-chain/modules/evm/rpc/namespaces/ethereum/miner/unsupported.go |
| ./injective-chain/modules/evm/rpc/namespaces/ethereum/net/api.go |
| ./injective-chain/modules/evm/rpc/namespaces/ethereum/personal/api.go |
| ./injective-chain/modules/evm/rpc/namespaces/ethereum/txpool/api.go |
| ./injective-chain/modules/evm/rpc/namespaces/ethereum/web3/api.go |
| ./injective-chain/modules/evm/rpc/stream/cond.go |
| ./injective-chain/modules/evm/rpc/stream/queue.go |
| ./injective-chain/modules/evm/rpc/stream/rpc.go |
| ./injective-chain/modules/evm/rpc/stream/stream.go |
| ./injective-chain/modules/evm/rpc/types/addrlock.go |
| ./injective-chain/modules/evm/rpc/types/block.go |
| ./injective-chain/modules/evm/rpc/types/parsed_tx.go |
| ./injective-chain/modules/evm/rpc/types/query_client.go |
| ./injective-chain/modules/evm/rpc/types/types.go |
| ./injective-chain/modules/evm/rpc/types/utils.go |
| ./injective-chain/modules/evm/simulation/config.go |
| ./injective-chain/modules/evm/simulation/decoder.go |
| ./injective-chain/modules/evm/simulation/genesis.go |
| ./injective-chain/modules/evm/simulation/operations.go |
| ./injective-chain/modules/evm/simulation/signer.go |
| ./injective-chain/modules/evm/statedb/access_list.go |
| ./injective-chain/modules/evm/statedb/config.go |
| ./injective-chain/modules/evm/statedb/interfaces.go |
| ./injective-chain/modules/evm/statedb/journal.go |
| ./injective-chain/modules/evm/statedb/native.go |
| ./injective-chain/modules/evm/statedb/state_object.go |
| ./injective-chain/modules/evm/statedb/statedb.go |
| ./injective-chain/modules/evm/statedb/transient_storage.go |
| ./injective-chain/modules/evm/tests/solidity/suites/basic/contracts/Counter.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/basic/contracts/Storage.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/basic/contracts/TestMessageCall.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/basic/contracts/test/Migrations.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/exception/contracts/TestRevert.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/exception/contracts/test/Migrations.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/initializable/contracts/Initializable.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/initializable/contracts/Petrifiable.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/initializable/contracts/TimeHelpers.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/initializable/contracts/Uint256Helpers.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/initializable/contracts/UnstructuredStorage.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/initializable/contracts/test/InitializableMock.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/initializable/contracts/test/Migrations.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/initializable-buidler/contracts/Initializable.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/initializable-buidler/contracts/Petrifiable.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/initializable-buidler/contracts/TimeHelpers.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/initializable-buidler/contracts/Uint256Helpers.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/initializable-buidler/contracts/UnstructuredStorage.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/initializable-buidler/contracts/test/InitializableMock.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/opcode/contracts/Migrations.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/opcode/contracts/OpCodes.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/proxy/contracts/DelegateProxy.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/proxy/contracts/DepositableDelegateProxy.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/proxy/contracts/DepositableStorage.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/proxy/contracts/ERCProxy.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/proxy/contracts/IsContract.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/proxy/contracts/UnstructuredStorage.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/proxy/contracts/test/DepositableDelegateProxyMock.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/proxy/contracts/test/EthSender.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/proxy/contracts/test/Migrations.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/proxy/contracts/test/ProxyTarget.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/Staking.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/StakingFactory.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/lib/Checkpointing.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/lib/os/Autopetrified.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/lib/os/DelegateProxy.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/lib/os/ERC20.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/lib/os/ERCProxy.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/lib/os/Initializable.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/lib/os/IsContract.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/lib/os/Migrations.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/lib/os/Petrifiable.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/lib/os/SafeERC20.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/lib/os/SafeMath.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/lib/os/SafeMath64.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/lib/os/ScriptHelpers.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/lib/os/TimeHelpers.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/lib/os/Uint256Helpers.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/lib/os/UnstructuredStorage.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/locking/ILockManager.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/locking/IStakingLocking.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/locking/TimeLockManager.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/proxies/StakingProxy.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/proxies/ThinProxy.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/standards/ERC900.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/test/TestImports.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/test/lib/EchidnaStaking.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/test/lib/ITokenController.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/test/lib/MiniMeToken.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/test/mocks/BadTokenMock.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/test/mocks/CheckpointingMock.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/test/mocks/ERC20.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/test/mocks/LockManagerMock.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/test/mocks/NoApproveTokenMock.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/test/mocks/StakingMock.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/test/mocks/StandardTokenMock.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/test/mocks/TimeHelpersMock.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/staking/contracts/test/mocks/TimeLockManagerMock.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/storage/contracts/EventTest.sol |
| ./injective-chain/modules/evm/tests/solidity/suites/storage/contracts/Storage.sol |
| ./injective-chain/modules/evm/testutil/abci.go |
| ./injective-chain/modules/evm/testutil/app.go |
| ./injective-chain/modules/evm/testutil/base_test_suite.go |
| ./injective-chain/modules/evm/testutil/config/test_encoding_config.go |
| ./injective-chain/modules/evm/testutil/config.go |
| ./injective-chain/modules/evm/testutil/constants.go |
| ./injective-chain/modules/evm/testutil/fund.go |
| ./injective-chain/modules/evm/testutil/signer.go |
| ./injective-chain/modules/evm/testutil/tx/cosmos.go |
| ./injective-chain/modules/evm/testutil/tx/eth.go |
| ./injective-chain/modules/evm/testutil/tx/signer.go |
| ./injective-chain/modules/evm/tracing/context.go |
| ./injective-chain/modules/evm/tracing/hooks.go |
| ./injective-chain/modules/evm/types/access_list.go |
| ./injective-chain/modules/evm/types/access_list_tx.go |
| ./injective-chain/modules/evm/types/access_tuple.pb.go |
| ./injective-chain/modules/evm/types/chain_config.go |
| ./injective-chain/modules/evm/types/chain_config.pb.go |
| ./injective-chain/modules/evm/types/codec.go |
| ./injective-chain/modules/evm/types/compiled_contract.go |
| ./injective-chain/modules/evm/types/dynamic_fee_tx.go |
| ./injective-chain/modules/evm/types/errors.go |
| ./injective-chain/modules/evm/types/eth.go |
| ./injective-chain/modules/evm/types/events.go |
| ./injective-chain/modules/evm/types/events.pb.go |
| ./injective-chain/modules/evm/types/genesis.go |
| ./injective-chain/modules/evm/types/genesis.pb.go |
| ./injective-chain/modules/evm/types/hooks.go |
| ./injective-chain/modules/evm/types/interfaces.go |
| ./injective-chain/modules/evm/types/key.go |
| ./injective-chain/modules/evm/types/legacy_tx.go |
| ./injective-chain/modules/evm/types/log.pb.go |
| ./injective-chain/modules/evm/types/logs.go |
| ./injective-chain/modules/evm/types/msg.go |
| ./injective-chain/modules/evm/types/params.go |
| ./injective-chain/modules/evm/types/params.pb.go |
| ./injective-chain/modules/evm/types/protocol.go |
| ./injective-chain/modules/evm/types/query.go |
| ./injective-chain/modules/evm/types/query.pb.go |
| ./injective-chain/modules/evm/types/query.pb.gw.go |
| ./injective-chain/modules/evm/types/response.go |
| ./injective-chain/modules/evm/types/state.pb.go |
| ./injective-chain/modules/evm/types/storage.go |
| ./injective-chain/modules/evm/types/trace_config.pb.go |
| ./injective-chain/modules/evm/types/tracer.go |
| ./injective-chain/modules/evm/types/transaction_logs.pb.go |
| ./injective-chain/modules/evm/types/tx.go |
| ./injective-chain/modules/evm/types/tx.pb.go |
| ./injective-chain/modules/evm/types/tx.pb.gw.go |
| ./injective-chain/modules/evm/types/tx_args.go |
| ./injective-chain/modules/evm/types/tx_data.go |
| ./injective-chain/modules/evm/types/tx_result.pb.go |
| ./injective-chain/modules/evm/types/utils.go |
| ./injective-chain/modules/exchange/abci.go |
| ./injective-chain/modules/exchange/client/cli/flags.go |
| ./injective-chain/modules/exchange/client/cli/parse.go |
| ./injective-chain/modules/exchange/client/cli/query.go |
| ./injective-chain/modules/exchange/client/cli/tx.go |
| ./injective-chain/modules/exchange/client/cli/tx_mito.go |
| ./injective-chain/modules/exchange/client/testutil/helpers.go |
| ./injective-chain/modules/exchange/exported/exported.go |
| ./injective-chain/modules/exchange/keeper/base/aggregate_volumes.go |
| ./injective-chain/modules/exchange/keeper/base/auction_exchange_transfer.go |
| ./injective-chain/modules/exchange/keeper/base/binary_options.go |
| ./injective-chain/modules/exchange/keeper/base/cid.go |
| ./injective-chain/modules/exchange/keeper/base/conditional_orders.go |
| ./injective-chain/modules/exchange/keeper/base/denom_min_notional.go |
| ./injective-chain/modules/exchange/keeper/base/deposit.go |
| ./injective-chain/modules/exchange/keeper/base/derivative_market_balances.go |
| ./injective-chain/modules/exchange/keeper/base/derivative_markets.go |
| ./injective-chain/modules/exchange/keeper/base/derivative_open_interest.go |
| ./injective-chain/modules/exchange/keeper/base/derivative_orders.go |
| ./injective-chain/modules/exchange/keeper/base/expiry_futures_markets.go |
| ./injective-chain/modules/exchange/keeper/base/fee_discount.go |
| ./injective-chain/modules/exchange/keeper/base/historical_records.go |
| ./injective-chain/modules/exchange/keeper/base/keeper.go |
| ./injective-chain/modules/exchange/keeper/base/log.go |
| ./injective-chain/modules/exchange/keeper/base/markets.go |
| ./injective-chain/modules/exchange/keeper/base/migrator.go |
| ./injective-chain/modules/exchange/keeper/base/orderbook.go |
| ./injective-chain/modules/exchange/keeper/base/params.go |
| ./injective-chain/modules/exchange/keeper/base/perpetual_markets.go |
| ./injective-chain/modules/exchange/keeper/base/positions.go |
| ./injective-chain/modules/exchange/keeper/base/rewards.go |
| ./injective-chain/modules/exchange/keeper/base/spot_markets.go |
| ./injective-chain/modules/exchange/keeper/base/spot_orders.go |
| ./injective-chain/modules/exchange/keeper/base/stake_grants.go |
| ./injective-chain/modules/exchange/keeper/base/subaccount.go |
| ./injective-chain/modules/exchange/keeper/base/utils.go |
| ./injective-chain/modules/exchange/keeper/binaryoptions/keeper.go |
| ./injective-chain/modules/exchange/keeper/binaryoptions/market.go |
| ./injective-chain/modules/exchange/keeper/derivative/keeper.go |
| ./injective-chain/modules/exchange/keeper/derivative/market.go |
| ./injective-chain/modules/exchange/keeper/derivative/order_book.go |
| ./injective-chain/modules/exchange/keeper/derivative/order_matching.go |
| ./injective-chain/modules/exchange/keeper/derivative/orders.go |
| ./injective-chain/modules/exchange/keeper/derivative/param_update.go |
| ./injective-chain/modules/exchange/keeper/derivative_liquidations.go |
| ./injective-chain/modules/exchange/keeper/events/event.go |
| ./injective-chain/modules/exchange/keeper/feediscounts/keeper.go |
| ./injective-chain/modules/exchange/keeper/fixed_gas.go |
| ./injective-chain/modules/exchange/keeper/genesis.go |
| ./injective-chain/modules/exchange/keeper/keeper.go |
| ./injective-chain/modules/exchange/keeper/marketfinder/market_finder.go |
| ./injective-chain/modules/exchange/keeper/metadata_invariants_check.go |
| ./injective-chain/modules/exchange/keeper/migrator.go |
| ./injective-chain/modules/exchange/keeper/msg_server.go |
| ./injective-chain/modules/exchange/keeper/msg_server_accounts.go |
| ./injective-chain/modules/exchange/keeper/msg_server_accounts_v1.go |
| ./injective-chain/modules/exchange/keeper/msg_server_binary_options.go |
| ./injective-chain/modules/exchange/keeper/msg_server_binary_options_v1.go |
| ./injective-chain/modules/exchange/keeper/msg_server_derivative.go |
| ./injective-chain/modules/exchange/keeper/msg_server_derivative_v1.go |
| ./injective-chain/modules/exchange/keeper/msg_server_general.go |
| ./injective-chain/modules/exchange/keeper/msg_server_spot.go |
| ./injective-chain/modules/exchange/keeper/msg_server_spot_v1.go |
| ./injective-chain/modules/exchange/keeper/msg_server_wasm_market_making.go |
| ./injective-chain/modules/exchange/keeper/msg_server_wasm_market_making_v1.go |
| ./injective-chain/modules/exchange/keeper/orderbook.go |
| ./injective-chain/modules/exchange/keeper/proposals/binary_options.go |
| ./injective-chain/modules/exchange/keeper/proposals/converter.go |
| ./injective-chain/modules/exchange/keeper/proposals/derivative.go |
| ./injective-chain/modules/exchange/keeper/proposals/fee_discounts.go |
| ./injective-chain/modules/exchange/keeper/proposals/keeper.go |
| ./injective-chain/modules/exchange/keeper/proposals/settlement.go |
| ./injective-chain/modules/exchange/keeper/proposals/spot.go |
| ./injective-chain/modules/exchange/keeper/proposals/trading.go |
| ./injective-chain/modules/exchange/keeper/query_server.go |
| ./injective-chain/modules/exchange/keeper/query_server_v1.go |
| ./injective-chain/modules/exchange/keeper/rewards/keeper.go |
| ./injective-chain/modules/exchange/keeper/rewards/reward_distribution.go |
| ./injective-chain/modules/exchange/keeper/rewards/reward_market_multiplier.go |
| ./injective-chain/modules/exchange/keeper/rewards/reward_market_qualification.go |
| ./injective-chain/modules/exchange/keeper/rewards/reward_pending_points.go |
| ./injective-chain/modules/exchange/keeper/rewards/reward_pending_pool.go |
| ./injective-chain/modules/exchange/keeper/rewards/reward_points.go |
| ./injective-chain/modules/exchange/keeper/rewards/reward_pool.go |
| ./injective-chain/modules/exchange/keeper/rewards/trades.go |
| ./injective-chain/modules/exchange/keeper/rewards/volatility_historical_record.go |
| ./injective-chain/modules/exchange/keeper/spot/keeper.go |
| ./injective-chain/modules/exchange/keeper/spot/market.go |
| ./injective-chain/modules/exchange/keeper/spot/order_book.go |
| ./injective-chain/modules/exchange/keeper/spot/order_matching.go |
| ./injective-chain/modules/exchange/keeper/spot/orders.go |
| ./injective-chain/modules/exchange/keeper/spot/param_update.go |
| ./injective-chain/modules/exchange/keeper/spot_orders.go |
| ./injective-chain/modules/exchange/keeper/subaccount/keeper.go |
| ./injective-chain/modules/exchange/keeper/utils/base_utils.go |
| ./injective-chain/modules/exchange/keeper/utils/converter.go |
| ./injective-chain/modules/exchange/keeper/utils/filter.go |
| ./injective-chain/modules/exchange/keeper/wasm/keeper.go |
| ./injective-chain/modules/exchange/migrations/v2/migrate.go |
| ./injective-chain/modules/exchange/module.go |
| ./injective-chain/modules/exchange/proposal_handler.go |
| ./injective-chain/modules/exchange/types/authz.pb.go |
| ./injective-chain/modules/exchange/types/authz_common.go |
| ./injective-chain/modules/exchange/types/authz_derivative.go |
| ./injective-chain/modules/exchange/types/authz_exchange_generic.go |
| ./injective-chain/modules/exchange/types/authz_spot.go |
| ./injective-chain/modules/exchange/types/codec.go |
| ./injective-chain/modules/exchange/types/common_order.go |
| ./injective-chain/modules/exchange/types/common_utils.go |
| ./injective-chain/modules/exchange/types/deposit.go |
| ./injective-chain/modules/exchange/types/derivative_orders.go |
| ./injective-chain/modules/exchange/types/errors.go |
| ./injective-chain/modules/exchange/types/events.pb.go |
| ./injective-chain/modules/exchange/types/exchange.go |
| ./injective-chain/modules/exchange/types/exchange.pb.go |
| ./injective-chain/modules/exchange/types/expected_keepers.go |
| ./injective-chain/modules/exchange/types/fee_discounts.go |
| ./injective-chain/modules/exchange/types/fee_validation.go |
| ./injective-chain/modules/exchange/types/genesis.go |
| ./injective-chain/modules/exchange/types/genesis.pb.go |
| ./injective-chain/modules/exchange/types/key.go |
| ./injective-chain/modules/exchange/types/market.go |
| ./injective-chain/modules/exchange/types/market_admin.go |
| ./injective-chain/modules/exchange/types/msgs.go |
| ./injective-chain/modules/exchange/types/msgs_validation.go |
| ./injective-chain/modules/exchange/types/params.go |
| ./injective-chain/modules/exchange/types/paramset.go |
| ./injective-chain/modules/exchange/types/positions.go |
| ./injective-chain/modules/exchange/types/proposal.go |
| ./injective-chain/modules/exchange/types/proposal.pb.go |
| ./injective-chain/modules/exchange/types/query.pb.go |
| ./injective-chain/modules/exchange/types/query.pb.gw.go |
| ./injective-chain/modules/exchange/types/spot_orders.go |
| ./injective-chain/modules/exchange/types/trading_rewards.go |
| ./injective-chain/modules/exchange/types/tx.pb.go |
| ./injective-chain/modules/exchange/types/v2/authz.go |
| ./injective-chain/modules/exchange/types/v2/authz.pb.go |
| ./injective-chain/modules/exchange/types/v2/authz_exchange_generic.go |
| ./injective-chain/modules/exchange/types/v2/codec.go |
| ./injective-chain/modules/exchange/types/v2/common_order.go |
| ./injective-chain/modules/exchange/types/v2/common_utils.go |
| ./injective-chain/modules/exchange/types/v2/conditional_orders.go |
| ./injective-chain/modules/exchange/types/v2/deposit.go |
| ./injective-chain/modules/exchange/types/v2/derivative.go |
| ./injective-chain/modules/exchange/types/v2/derivative_orders.go |
| ./injective-chain/modules/exchange/types/v2/events.go |
| ./injective-chain/modules/exchange/types/v2/events.pb.go |
| ./injective-chain/modules/exchange/types/v2/exchange.go |
| ./injective-chain/modules/exchange/types/v2/exchange.pb.go |
| ./injective-chain/modules/exchange/types/v2/fee_discounts.go |
| ./injective-chain/modules/exchange/types/v2/fee_validation.go |
| ./injective-chain/modules/exchange/types/v2/genesis.go |
| ./injective-chain/modules/exchange/types/v2/genesis.pb.go |
| ./injective-chain/modules/exchange/types/v2/market.go |
| ./injective-chain/modules/exchange/types/v2/market.pb.go |
| ./injective-chain/modules/exchange/types/v2/market_admin.go |
| ./injective-chain/modules/exchange/types/v2/msgs.go |
| ./injective-chain/modules/exchange/types/v2/order.pb.go |
| ./injective-chain/modules/exchange/types/v2/orderbook.go |
| ./injective-chain/modules/exchange/types/v2/orderbook.pb.go |
| ./injective-chain/modules/exchange/types/v2/params.go |
| ./injective-chain/modules/exchange/types/v2/position.go |
| ./injective-chain/modules/exchange/types/v2/proposal.go |
| ./injective-chain/modules/exchange/types/v2/proposal.pb.go |
| ./injective-chain/modules/exchange/types/v2/query.pb.go |
| ./injective-chain/modules/exchange/types/v2/query.pb.gw.go |
| ./injective-chain/modules/exchange/types/v2/spot.go |
| ./injective-chain/modules/exchange/types/v2/spot_orders.go |
| ./injective-chain/modules/exchange/types/v2/stake_grants.go |
| ./injective-chain/modules/exchange/types/v2/subaccount.go |
| ./injective-chain/modules/exchange/types/v2/trade.go |
| ./injective-chain/modules/exchange/types/v2/tx.pb.go |
| ./injective-chain/modules/exchange/types/v2/volume_record.go |
| ./injective-chain/modules/exchange/types/versions.go |
| ./injective-chain/modules/exchange/types/volume_record.go |
| ./injective-chain/modules/exchange/types/wasm_privileged_action.go |
| ./injective-chain/modules/exchange/types/wasm_trade_summary.go |
| ./injective-chain/modules/exchange/types/wasm_trades.go |
| ./injective-chain/modules/insurance/abci.go |
| ./injective-chain/modules/insurance/client/cli/flags.go |
| ./injective-chain/modules/insurance/client/cli/query.go |
| ./injective-chain/modules/insurance/client/cli/tx.go |
| ./injective-chain/modules/insurance/client/testutil/helpers.go |
| ./injective-chain/modules/insurance/exported/exported.go |
| ./injective-chain/modules/insurance/genesis.go |
| ./injective-chain/modules/insurance/keeper/grpc_query.go |
| ./injective-chain/modules/insurance/keeper/insurance.go |
| ./injective-chain/modules/insurance/keeper/keeper.go |
| ./injective-chain/modules/insurance/keeper/migrator.go |
| ./injective-chain/modules/insurance/keeper/msg_server.go |
| ./injective-chain/modules/insurance/keeper/params.go |
| ./injective-chain/modules/insurance/keeper/share.go |
| ./injective-chain/modules/insurance/migrations/v2/migrate.go |
| ./injective-chain/modules/insurance/module.go |
| ./injective-chain/modules/insurance/types/codec.go |
| ./injective-chain/modules/insurance/types/errors.go |
| ./injective-chain/modules/insurance/types/events.go |
| ./injective-chain/modules/insurance/types/events.pb.go |
| ./injective-chain/modules/insurance/types/expected_keepers.go |
| ./injective-chain/modules/insurance/types/genesis.go |
| ./injective-chain/modules/insurance/types/genesis.pb.go |
| ./injective-chain/modules/insurance/types/insurance.go |
| ./injective-chain/modules/insurance/types/insurance.pb.go |
| ./injective-chain/modules/insurance/types/key.go |
| ./injective-chain/modules/insurance/types/msgs.go |
| ./injective-chain/modules/insurance/types/params.go |
| ./injective-chain/modules/insurance/types/paramset.go |
| ./injective-chain/modules/insurance/types/query.pb.go |
| ./injective-chain/modules/insurance/types/query.pb.gw.go |
| ./injective-chain/modules/insurance/types/tx.pb.go |
| ./injective-chain/modules/ocr/abci.go |
| ./injective-chain/modules/ocr/client/cli/flags.go |
| ./injective-chain/modules/ocr/client/cli/query.go |
| ./injective-chain/modules/ocr/client/cli/tx.go |
| ./injective-chain/modules/ocr/client/testutil/helpers.go |
| ./injective-chain/modules/ocr/exported/exported.go |
| ./injective-chain/modules/ocr/genesis.go |
| ./injective-chain/modules/ocr/keeper/grpc_query.go |
| ./injective-chain/modules/ocr/keeper/hooks.go |
| ./injective-chain/modules/ocr/keeper/keeper.go |
| ./injective-chain/modules/ocr/keeper/migrator.go |
| ./injective-chain/modules/ocr/keeper/msg_server.go |
| ./injective-chain/modules/ocr/keeper/observations.go |
| ./injective-chain/modules/ocr/keeper/ocr_config.go |
| ./injective-chain/modules/ocr/keeper/ocr_report.go |
| ./injective-chain/modules/ocr/keeper/ocr_transient.go |
| ./injective-chain/modules/ocr/keeper/params.go |
| ./injective-chain/modules/ocr/keeper/reward_pool.go |
| ./injective-chain/modules/ocr/keeper/transmissions.go |
| ./injective-chain/modules/ocr/migrations/v2/migrate.go |
| ./injective-chain/modules/ocr/module.go |
| ./injective-chain/modules/ocr/proposal_handler.go |
| ./injective-chain/modules/ocr/types/codec.go |
| ./injective-chain/modules/ocr/types/errors.go |
| ./injective-chain/modules/ocr/types/expected_keepers.go |
| ./injective-chain/modules/ocr/types/genesis.go |
| ./injective-chain/modules/ocr/types/genesis.pb.go |
| ./injective-chain/modules/ocr/types/hooks.go |
| ./injective-chain/modules/ocr/types/key.go |
| ./injective-chain/modules/ocr/types/msgs.go |
| ./injective-chain/modules/ocr/types/ocr.pb.go |
| ./injective-chain/modules/ocr/types/params.go |
| ./injective-chain/modules/ocr/types/proposal.go |
| ./injective-chain/modules/ocr/types/query.pb.go |
| ./injective-chain/modules/ocr/types/query.pb.gw.go |
| ./injective-chain/modules/ocr/types/tx.pb.go |
| ./injective-chain/modules/ocr/types/types.go |
| ./injective-chain/modules/oracle/abci.go |
| ./injective-chain/modules/oracle/client/cli/query.go |
| ./injective-chain/modules/oracle/client/cli/tx.go |
| ./injective-chain/modules/oracle/client/testutil/helpers.go |
| ./injective-chain/modules/oracle/exported/exported.go |
| ./injective-chain/modules/oracle/keeper/band_ibc_oracle.go |
| ./injective-chain/modules/oracle/keeper/band_oracle.go |
| ./injective-chain/modules/oracle/keeper/chainlink_data_streams_msg_server.go |
| ./injective-chain/modules/oracle/keeper/chainlink_data_streams_oracle.go |
| ./injective-chain/modules/oracle/keeper/chainlink_data_streams_verifier.go |
| ./injective-chain/modules/oracle/keeper/chainlink_oracle.go |
| ./injective-chain/modules/oracle/keeper/coinbase_msg_server.go |
| ./injective-chain/modules/oracle/keeper/coinbase_oracle.go |
| ./injective-chain/modules/oracle/keeper/genesis.go |
| ./injective-chain/modules/oracle/keeper/grpc_query.go |
| ./injective-chain/modules/oracle/keeper/hooks.go |
| ./injective-chain/modules/oracle/keeper/keeper.go |
| ./injective-chain/modules/oracle/keeper/migrator.go |
| ./injective-chain/modules/oracle/keeper/msg_server.go |
| ./injective-chain/modules/oracle/keeper/params.go |
| ./injective-chain/modules/oracle/keeper/pricefeed_msg_server.go |
| ./injective-chain/modules/oracle/keeper/pricefeed_oracle.go |
| ./injective-chain/modules/oracle/keeper/provider_msg_server.go |
| ./injective-chain/modules/oracle/keeper/provider_oracle.go |
| ./injective-chain/modules/oracle/keeper/pyth_msg_server.go |
| ./injective-chain/modules/oracle/keeper/pyth_oracle.go |
| ./injective-chain/modules/oracle/keeper/stork_msg_server.go |
| ./injective-chain/modules/oracle/keeper/stork_oracle.go |
| ./injective-chain/modules/oracle/keeper/utils.go |
| ./injective-chain/modules/oracle/keeper/view.go |
| ./injective-chain/modules/oracle/keeper/volatility_historical_record.go |
| ./injective-chain/modules/oracle/migrations/v2/migrate.go |
| ./injective-chain/modules/oracle/module.go |
| ./injective-chain/modules/oracle/proposal_handler.go |
| ./injective-chain/modules/oracle/types/chainlink_data_streams.go |
| ./injective-chain/modules/oracle/types/codec.go |
| ./injective-chain/modules/oracle/types/coinbase_oracle.go |
| ./injective-chain/modules/oracle/types/errors.go |
| ./injective-chain/modules/oracle/types/events.pb.go |
| ./injective-chain/modules/oracle/types/expected_keepers.go |
| ./injective-chain/modules/oracle/types/genesis.go |
| ./injective-chain/modules/oracle/types/genesis.pb.go |
| ./injective-chain/modules/oracle/types/key.go |
| ./injective-chain/modules/oracle/types/msgs.go |
| ./injective-chain/modules/oracle/types/oracle.go |
| ./injective-chain/modules/oracle/types/oracle.pb.go |
| ./injective-chain/modules/oracle/types/params.go |
| ./injective-chain/modules/oracle/types/proposal.go |
| ./injective-chain/modules/oracle/types/proposal.pb.go |
| ./injective-chain/modules/oracle/types/pyth.go |
| ./injective-chain/modules/oracle/types/query.pb.go |
| ./injective-chain/modules/oracle/types/query.pb.gw.go |
| ./injective-chain/modules/oracle/types/stork.go |
| ./injective-chain/modules/oracle/types/stork_oracle.go |
| ./injective-chain/modules/oracle/types/tx.pb.go |
| ./injective-chain/modules/peggy/testpeggy/common.go |
| ./injective-chain/modules/peggy/testpeggy/suite.go |
| ./injective-chain/modules/peggy/testpeggy/util.go |
| ./injective-chain/modules/permissions/client/cli/query.go |
| ./injective-chain/modules/permissions/client/cli/tx.go |
| ./injective-chain/modules/permissions/contract-hook-example/evm/RestrictAllTransfersHook.abigen.go |
| ./injective-chain/modules/permissions/contract-hook-example/evm/RestrictSpecificAddressTransferHook.abigen.go |
| ./injective-chain/modules/permissions/contract-hook-example/src/contract.rs |
| ./injective-chain/modules/permissions/contract-hook-example/src/error.rs |
| ./injective-chain/modules/permissions/contract-hook-example/src/lib.rs |
| ./injective-chain/modules/permissions/contract-hook-example/src/msg.rs |
| ./injective-chain/modules/permissions/exported/exported.go |
| ./injective-chain/modules/permissions/integration/utils/utils.go |
| ./injective-chain/modules/permissions/keeper/actor_roles.go |
| ./injective-chain/modules/permissions/keeper/evm_hook.go |
| ./injective-chain/modules/permissions/keeper/evm_ownable.go |
| ./injective-chain/modules/permissions/keeper/genesis.go |
| ./injective-chain/modules/permissions/keeper/grpc_query.go |
| ./injective-chain/modules/permissions/keeper/keeper.go |
| ./injective-chain/modules/permissions/keeper/keys.go |
| ./injective-chain/modules/permissions/keeper/msg_server.go |
| ./injective-chain/modules/permissions/keeper/namespace.go |
| ./injective-chain/modules/permissions/keeper/params.go |
| ./injective-chain/modules/permissions/keeper/policy.go |
| ./injective-chain/modules/permissions/keeper/role_managers.go |
| ./injective-chain/modules/permissions/keeper/send_restriction.go |
| ./injective-chain/modules/permissions/keeper/vouchers.go |
| ./injective-chain/modules/permissions/keeper/wasm_hook.go |
| ./injective-chain/modules/permissions/module/module.go |
| ./injective-chain/modules/permissions/types/codec.go |
| ./injective-chain/modules/permissions/types/common.go |
| ./injective-chain/modules/permissions/types/defaults.go |
| ./injective-chain/modules/permissions/types/errors.go |
| ./injective-chain/modules/permissions/types/events.pb.go |
| ./injective-chain/modules/permissions/types/expected_keepers.go |
| ./injective-chain/modules/permissions/types/genesis.go |
| ./injective-chain/modules/permissions/types/genesis.pb.go |
| ./injective-chain/modules/permissions/types/msgs.go |
| ./injective-chain/modules/permissions/types/namespace.go |
| ./injective-chain/modules/permissions/types/params.go |
| ./injective-chain/modules/permissions/types/params.pb.go |
| ./injective-chain/modules/permissions/types/permissions.pb.go |
| ./injective-chain/modules/permissions/types/query.pb.go |
| ./injective-chain/modules/permissions/types/query.pb.gw.go |
| ./injective-chain/modules/permissions/types/tx.pb.go |
| ./injective-chain/modules/permissions/types/types.go |
| ./injective-chain/modules/permissions/types/wasm.go |
| ./injective-chain/modules/tokenfactory/client/cli/query.go |
| ./injective-chain/modules/tokenfactory/client/cli/tx.go |
| ./injective-chain/modules/tokenfactory/exported/exported.go |
| ./injective-chain/modules/tokenfactory/keeper/admins.go |
| ./injective-chain/modules/tokenfactory/keeper/bankactions.go |
| ./injective-chain/modules/tokenfactory/keeper/burn_permissions.go |
| ./injective-chain/modules/tokenfactory/keeper/createdenom.go |
| ./injective-chain/modules/tokenfactory/keeper/creators.go |
| ./injective-chain/modules/tokenfactory/keeper/genesis.go |
| ./injective-chain/modules/tokenfactory/keeper/grpc_query.go |
| ./injective-chain/modules/tokenfactory/keeper/keeper.go |
| ./injective-chain/modules/tokenfactory/keeper/migrator.go |
| ./injective-chain/modules/tokenfactory/keeper/msg_server.go |
| ./injective-chain/modules/tokenfactory/keeper/params.go |
| ./injective-chain/modules/tokenfactory/migrations/v2/migrate.go |
| ./injective-chain/modules/tokenfactory/module.go |
| ./injective-chain/modules/tokenfactory/testtokenfactory/test_suite.go |
| ./injective-chain/modules/tokenfactory/types/authorityMetadata.go |
| ./injective-chain/modules/tokenfactory/types/authorityMetadata.pb.go |
| ./injective-chain/modules/tokenfactory/types/codec.go |
| ./injective-chain/modules/tokenfactory/types/denoms.go |
| ./injective-chain/modules/tokenfactory/types/errors.go |
| ./injective-chain/modules/tokenfactory/types/events.pb.go |
| ./injective-chain/modules/tokenfactory/types/expected_keepers.go |
| ./injective-chain/modules/tokenfactory/types/genesis.go |
| ./injective-chain/modules/tokenfactory/types/genesis.pb.go |
| ./injective-chain/modules/tokenfactory/types/keys.go |
| ./injective-chain/modules/tokenfactory/types/msgs.go |
| ./injective-chain/modules/tokenfactory/types/params.go |
| ./injective-chain/modules/tokenfactory/types/params.pb.go |
| ./injective-chain/modules/tokenfactory/types/query.pb.go |
| ./injective-chain/modules/tokenfactory/types/query.pb.gw.go |
| ./injective-chain/modules/tokenfactory/types/tx.pb.go |
| ./injective-chain/modules/txfees/abci.go |
| ./injective-chain/modules/txfees/client/cli/query.go |
| ./injective-chain/modules/txfees/keeper/feedecorator.go |
| ./injective-chain/modules/txfees/keeper/genesis.go |
| ./injective-chain/modules/txfees/keeper/grpc_query.go |
| ./injective-chain/modules/txfees/keeper/keeper.go |
| ./injective-chain/modules/txfees/keeper/mempool-1559/feestate.go |
| ./injective-chain/modules/txfees/keeper/mempool1559.go |
| ./injective-chain/modules/txfees/keeper/msg_server.go |
| ./injective-chain/modules/txfees/keeper/params.go |
| ./injective-chain/modules/txfees/module.go |
| ./injective-chain/modules/txfees/osmosis/types/query.pb.go |
| ./injective-chain/modules/txfees/osmosis/types/query.pb.gw.go |
| ./injective-chain/modules/txfees/testtxfees/suite.go |
| ./injective-chain/modules/txfees/types/codec.go |
| ./injective-chain/modules/txfees/types/errors.go |
| ./injective-chain/modules/txfees/types/events.go |
| ./injective-chain/modules/txfees/types/expected_keepers.go |
| ./injective-chain/modules/txfees/types/genesis.go |
| ./injective-chain/modules/txfees/types/genesis.pb.go |
| ./injective-chain/modules/txfees/types/keys.go |
| ./injective-chain/modules/txfees/types/params.go |
| ./injective-chain/modules/txfees/types/query.pb.go |
| ./injective-chain/modules/txfees/types/query.pb.gw.go |
| ./injective-chain/modules/txfees/types/tx.pb.go |
| ./injective-chain/modules/txfees/types/txfees.pb.go |
| ./injective-chain/modules/wasmx/abci.go |
| ./injective-chain/modules/wasmx/client/cli/query.go |
| ./injective-chain/modules/wasmx/client/cli/tx.go |
| ./injective-chain/modules/wasmx/exported/exported.go |
| ./injective-chain/modules/wasmx/keeper/custom.go |
| ./injective-chain/modules/wasmx/keeper/genesis.go |
| ./injective-chain/modules/wasmx/keeper/grpc_query.go |
| ./injective-chain/modules/wasmx/keeper/keeper.go |
| ./injective-chain/modules/wasmx/keeper/migrator.go |
| ./injective-chain/modules/wasmx/keeper/msg_server.go |
| ./injective-chain/modules/wasmx/keeper/params.go |
| ./injective-chain/modules/wasmx/keeper/registry.go |
| ./injective-chain/modules/wasmx/keeper/storage.go |
| ./injective-chain/modules/wasmx/keeper/wasm.go |
| ./injective-chain/modules/wasmx/migrations/v2/migrate.go |
| ./injective-chain/modules/wasmx/module.go |
| ./injective-chain/modules/wasmx/proposal_handler.go |
| ./injective-chain/modules/wasmx/types/authz.go |
| ./injective-chain/modules/wasmx/types/authz.pb.go |
| ./injective-chain/modules/wasmx/types/codec.go |
| ./injective-chain/modules/wasmx/types/custom_execution.go |
| ./injective-chain/modules/wasmx/types/errors.go |
| ./injective-chain/modules/wasmx/types/events.pb.go |
| ./injective-chain/modules/wasmx/types/exec_callback_msgs.go |
| ./injective-chain/modules/wasmx/types/exec_msgs.go |
| ./injective-chain/modules/wasmx/types/expected_keepers.go |
| ./injective-chain/modules/wasmx/types/genesis.go |
| ./injective-chain/modules/wasmx/types/genesis.pb.go |
| ./injective-chain/modules/wasmx/types/key.go |
| ./injective-chain/modules/wasmx/types/msgs.go |
| ./injective-chain/modules/wasmx/types/params.go |
| ./injective-chain/modules/wasmx/types/paramset.go |
| ./injective-chain/modules/wasmx/types/proposal.go |
| ./injective-chain/modules/wasmx/types/proposal.pb.go |
| ./injective-chain/modules/wasmx/types/query.pb.go |
| ./injective-chain/modules/wasmx/types/query.pb.gw.go |
| ./injective-chain/modules/wasmx/types/tx.pb.go |
| ./injective-chain/modules/wasmx/types/util.go |
| ./injective-chain/modules/wasmx/types/wasmx.pb.go |
| ./injective-chain/server/indexer/kv_indexer.go |
| ./injective-chain/server/indexer_service.go |
| ./injective-chain/server/jsonrpc/json_rpc.go |
| ./injective-chain/server/jsonrpc/json_rpc_ws.go |
| ./injective-chain/stream/client/stream_client.go |
| ./injective-chain/stream/server/events_publisher.go |
| ./injective-chain/stream/server/handlers.go |
| ./injective-chain/stream/server/server_filters.go |
| ./injective-chain/stream/server/stream_server.go |
| ./injective-chain/stream/server/utils.go |
| ./injective-chain/stream/test/fixtures.go |
| ./injective-chain/stream/types/query.pb.go |
| ./injective-chain/stream/types/request.go |
| ./injective-chain/stream/types/v2/query.pb.go |
| ./injective-chain/stream/types/v2/request.go |
| ./injective-chain/stream/types/v2/response.go |
| ./injective-chain/types/account.go |
| ./injective-chain/types/account.pb.go |
| ./injective-chain/types/block.go |
| ./injective-chain/types/chain_id.go |
| ./injective-chain/types/codec.go |
| ./injective-chain/types/coin.go |
| ./injective-chain/types/config.go |
| ./injective-chain/types/errors.go |
| ./injective-chain/types/gas.go |
| ./injective-chain/types/indexer.go |
| ./injective-chain/types/indexer.pb.go |
| ./injective-chain/types/int.go |
| ./injective-chain/types/tx_ext.pb.go |
| ./injective-chain/types/tx_response.pb.go |
| ./injective-chain/types/util.go |
| ./injective-chain/types/validation.go |
| ./injective-chain/version/version.go |
| ./injective-chain/wasmbinding/bindings/msg.go |
| ./injective-chain/wasmbinding/bindings/query.go |
| ./injective-chain/wasmbinding/message_plugin.go |
| ./injective-chain/wasmbinding/queries.go |
| ./injective-chain/wasmbinding/query_plugin.go |
| ./injective-chain/wasmbinding/wasm.go |
| ./injective-chain/websocket/websocket.go |
| ./injective-chain/websocket/websocket_stream.go |
| ./interchaintest/circle/create_namespace.go |
| ./interchaintest/circle/deploy_permissions_hook.go |
| ./interchaintest/circle/deploy_stablecoin.go |
| ./interchaintest/circle/helpers.go |
| ./interchaintest/circle/mint_usdc.go |
| ./interchaintest/circle/pause_usdc.go |
| ./interchaintest/foundry/container.go |
| ./interchaintest/helpers/comet.go |
| ./interchaintest/helpers/cw.go |
| ./interchaintest/helpers/cw_types.go |
| ./interchaintest/helpers/dynamic_fee.go |
| ./interchaintest/helpers/eth_keys.go |
| ./interchaintest/helpers/eth_tx.go |
| ./interchaintest/helpers/exchange.go |
| ./interchaintest/helpers/globals.go |
| ./interchaintest/helpers/gov.go |
| ./interchaintest/helpers/hyperlane.go |
| ./interchaintest/helpers/ibchooks.go |
| ./interchaintest/helpers/keyring.go |
| ./interchaintest/helpers/peggy.go |
| ./interchaintest/helpers/query.go |
| ./interchaintest/helpers/staking.go |
| ./interchaintest/helpers/tokenfactory.go |
| ./interchaintest/helpers/tx.go |
| ./interchaintest/helpers/users.go |
| ./interchaintest/security/wasm-auth-evm-attack/src/contract.rs |
| ./interchaintest/security/wasm-auth-evm-attack/src/lib.rs |
| ./interchaintest/security/wasm-auth-evm-attack/src/msg.rs |
| ./interchaintest/security/wasm-evm-attack/src/contract.rs |
| ./interchaintest/security/wasm-evm-attack/src/lib.rs |
| ./interchaintest/security/wasm-evm-attack/src/msg.rs |
| ./interchaintest/setup.go |
| ./interchaintest/solidity/Counter.go |
| ./interchaintest/solidity/Counter.sol |
| ./interchaintest/solidity/generate.go |
| ./interchaintest/tools/chainlink_streams_ws/main.go |
| ./interchaintest/tools/chainlink_verifier_dump/main.go |
| ./peggo/migration/mainnet/PeggyNew.sol |
| ./peggo/migration/mainnet/PeggyOld.sol |
| ./peggo/solidity/wrappers/HashingTest.sol/wrapper.go |
| ./peggo/solidity/wrappers/InjToken/erc20.go |
| ./peggo/solidity/wrappers/InjToken/inj_erc20.go |
| ./peggo/solidity/wrappers/Peggy/peggy.go |
| ./peggo/solidity/wrappers/TestERC20.sol/wrapper.go |
| ./peggo/test/peggo/constants.go |
| ./peggo/test/peggo/utils.go |
| ./scripts/align_deps.go |
| ./scripts/compare-store-hashes/main.go |
| ./scripts/docs/document_error_codes_script.go |
| ./scripts/iavl-key-compare/main.go |
| ./version/version.go |
| Totals: 917 |

