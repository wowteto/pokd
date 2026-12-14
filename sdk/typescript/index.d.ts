export interface PokdStatus {
  node_info: { network: string };
  sync_info: { latest_block_height: string; catching_up: boolean };
  validator_info: { address: string };
}

export interface PokdValidator {
  address: string;
  pub_key: { type: string; value: string };
  voting_power: string;
  name?: string;
}

export declare class PokdClient {
  constructor(baseUrl: string);
  readonly baseUrl: string;
  status(): Promise<PokdStatus>;
  validators(height?: number): Promise<{ validators: PokdValidator[] }>;
  block(height?: number): Promise<unknown>;
  txByHash(hash: string): Promise<unknown>;
  broadcastTxSync(txBytesBase64: string): Promise<unknown>;
}

export default PokdClient;
