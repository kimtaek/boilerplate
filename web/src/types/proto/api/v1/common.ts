/* eslint-disable */
import _m0 from "protobufjs/minimal";

export const protobufPackage = "boilerplate.api.v1";

export enum UserStatus {
  USER_STATUS_UNSPECIFIED = "USER_STATUS_UNSPECIFIED",
  USER_STATUS_ACTIVE = "USER_STATUS_ACTIVE",
  USER_STATUS_DISABLED = "USER_STATUS_DISABLED",
  UNRECOGNIZED = "UNRECOGNIZED",
}

export function userStatusFromJSON(object: any): UserStatus {
  switch (object) {
    case 0:
    case "USER_STATUS_UNSPECIFIED":
      return UserStatus.USER_STATUS_UNSPECIFIED;
    case 1:
    case "USER_STATUS_ACTIVE":
      return UserStatus.USER_STATUS_ACTIVE;
    case 2:
    case "USER_STATUS_DISABLED":
      return UserStatus.USER_STATUS_DISABLED;
    case -1:
    case "UNRECOGNIZED":
    default:
      return UserStatus.UNRECOGNIZED;
  }
}

export function userStatusToNumber(object: UserStatus): number {
  switch (object) {
    case UserStatus.USER_STATUS_UNSPECIFIED:
      return 0;
    case UserStatus.USER_STATUS_ACTIVE:
      return 1;
    case UserStatus.USER_STATUS_DISABLED:
      return 2;
    case UserStatus.UNRECOGNIZED:
    default:
      return -1;
  }
}

export interface Metadata {
  totalPage: number;
  totalItem: number;
  currentPage: number;
  perPage: number;
}

function createBaseMetadata(): Metadata {
  return { totalPage: 0, totalItem: 0, currentPage: 0, perPage: 0 };
}

export const Metadata = {
  encode(message: Metadata, writer: _m0.Writer = _m0.Writer.create()): _m0.Writer {
    if (message.totalPage !== 0) {
      writer.uint32(8).int32(message.totalPage);
    }
    if (message.totalItem !== 0) {
      writer.uint32(16).int32(message.totalItem);
    }
    if (message.currentPage !== 0) {
      writer.uint32(24).int32(message.currentPage);
    }
    if (message.perPage !== 0) {
      writer.uint32(32).int32(message.perPage);
    }
    return writer;
  },

  decode(input: _m0.Reader | Uint8Array, length?: number): Metadata {
    const reader = input instanceof _m0.Reader ? input : _m0.Reader.create(input);
    let end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseMetadata();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1:
          if (tag !== 8) {
            break;
          }

          message.totalPage = reader.int32();
          continue;
        case 2:
          if (tag !== 16) {
            break;
          }

          message.totalItem = reader.int32();
          continue;
        case 3:
          if (tag !== 24) {
            break;
          }

          message.currentPage = reader.int32();
          continue;
        case 4:
          if (tag !== 32) {
            break;
          }

          message.perPage = reader.int32();
          continue;
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skipType(tag & 7);
    }
    return message;
  },

  create(base?: DeepPartial<Metadata>): Metadata {
    return Metadata.fromPartial(base ?? {});
  },

  fromPartial(object: DeepPartial<Metadata>): Metadata {
    const message = createBaseMetadata();
    message.totalPage = object.totalPage ?? 0;
    message.totalItem = object.totalItem ?? 0;
    message.currentPage = object.currentPage ?? 0;
    message.perPage = object.perPage ?? 0;
    return message;
  },
};

type Builtin = Date | Function | Uint8Array | string | number | boolean | undefined;

export type DeepPartial<T> = T extends Builtin ? T
  : T extends Array<infer U> ? Array<DeepPartial<U>> : T extends ReadonlyArray<infer U> ? ReadonlyArray<DeepPartial<U>>
  : T extends {} ? { [K in keyof T]?: DeepPartial<T[K]> }
  : Partial<T>;
