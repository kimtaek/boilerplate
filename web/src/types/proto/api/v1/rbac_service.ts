/* eslint-disable */
import Long from "long";
import _m0 from "protobufjs/minimal";

export const protobufPackage = "boilerplate.api.v1";

export interface Role {
  id: number;
  code: string;
  name: string;
  permissions: string[];
}

export interface GetCurrentPermissionContextRequest {
}

export interface GetCurrentPermissionContextResponse {
  userId: number;
  permissions: string[];
}

export interface ListRolesRequest {
}

export interface ListRolesResponse {
  roles: Role[];
}

export interface UpsertRoleRequest {
  role?: Role | undefined;
}

export interface UpsertRoleResponse {
  role?: Role | undefined;
}

export interface DeleteRoleRequest {
  id: number;
}

export interface DeleteRoleResponse {
}

export interface GetUserAccessRequest {
  userId: number;
}

export interface GetUserAccessResponse {
  roleIds: number[];
}

export interface UpdateUserAccessRequest {
  userId: number;
  roleIds: number[];
}

export interface UpdateUserAccessResponse {
  roleIds: number[];
}

function createBaseRole(): Role {
  return { id: 0, code: "", name: "", permissions: [] };
}

export const Role = {
  encode(message: Role, writer: _m0.Writer = _m0.Writer.create()): _m0.Writer {
    if (message.id !== 0) {
      writer.uint32(8).int64(message.id);
    }
    if (message.code !== "") {
      writer.uint32(18).string(message.code);
    }
    if (message.name !== "") {
      writer.uint32(26).string(message.name);
    }
    for (const v of message.permissions) {
      writer.uint32(34).string(v!);
    }
    return writer;
  },

  decode(input: _m0.Reader | Uint8Array, length?: number): Role {
    const reader = input instanceof _m0.Reader ? input : _m0.Reader.create(input);
    let end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseRole();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1:
          if (tag !== 8) {
            break;
          }

          message.id = longToNumber(reader.int64() as Long);
          continue;
        case 2:
          if (tag !== 18) {
            break;
          }

          message.code = reader.string();
          continue;
        case 3:
          if (tag !== 26) {
            break;
          }

          message.name = reader.string();
          continue;
        case 4:
          if (tag !== 34) {
            break;
          }

          message.permissions.push(reader.string());
          continue;
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skipType(tag & 7);
    }
    return message;
  },

  create(base?: DeepPartial<Role>): Role {
    return Role.fromPartial(base ?? {});
  },

  fromPartial(object: DeepPartial<Role>): Role {
    const message = createBaseRole();
    message.id = object.id ?? 0;
    message.code = object.code ?? "";
    message.name = object.name ?? "";
    message.permissions = object.permissions?.map((e) => e) || [];
    return message;
  },
};

function createBaseGetCurrentPermissionContextRequest(): GetCurrentPermissionContextRequest {
  return {};
}

export const GetCurrentPermissionContextRequest = {
  encode(_: GetCurrentPermissionContextRequest, writer: _m0.Writer = _m0.Writer.create()): _m0.Writer {
    return writer;
  },

  decode(input: _m0.Reader | Uint8Array, length?: number): GetCurrentPermissionContextRequest {
    const reader = input instanceof _m0.Reader ? input : _m0.Reader.create(input);
    let end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetCurrentPermissionContextRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skipType(tag & 7);
    }
    return message;
  },

  create(base?: DeepPartial<GetCurrentPermissionContextRequest>): GetCurrentPermissionContextRequest {
    return GetCurrentPermissionContextRequest.fromPartial(base ?? {});
  },

  fromPartial(_: DeepPartial<GetCurrentPermissionContextRequest>): GetCurrentPermissionContextRequest {
    const message = createBaseGetCurrentPermissionContextRequest();
    return message;
  },
};

function createBaseGetCurrentPermissionContextResponse(): GetCurrentPermissionContextResponse {
  return { userId: 0, permissions: [] };
}

export const GetCurrentPermissionContextResponse = {
  encode(message: GetCurrentPermissionContextResponse, writer: _m0.Writer = _m0.Writer.create()): _m0.Writer {
    if (message.userId !== 0) {
      writer.uint32(8).int64(message.userId);
    }
    for (const v of message.permissions) {
      writer.uint32(18).string(v!);
    }
    return writer;
  },

  decode(input: _m0.Reader | Uint8Array, length?: number): GetCurrentPermissionContextResponse {
    const reader = input instanceof _m0.Reader ? input : _m0.Reader.create(input);
    let end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetCurrentPermissionContextResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1:
          if (tag !== 8) {
            break;
          }

          message.userId = longToNumber(reader.int64() as Long);
          continue;
        case 2:
          if (tag !== 18) {
            break;
          }

          message.permissions.push(reader.string());
          continue;
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skipType(tag & 7);
    }
    return message;
  },

  create(base?: DeepPartial<GetCurrentPermissionContextResponse>): GetCurrentPermissionContextResponse {
    return GetCurrentPermissionContextResponse.fromPartial(base ?? {});
  },

  fromPartial(object: DeepPartial<GetCurrentPermissionContextResponse>): GetCurrentPermissionContextResponse {
    const message = createBaseGetCurrentPermissionContextResponse();
    message.userId = object.userId ?? 0;
    message.permissions = object.permissions?.map((e) => e) || [];
    return message;
  },
};

function createBaseListRolesRequest(): ListRolesRequest {
  return {};
}

export const ListRolesRequest = {
  encode(_: ListRolesRequest, writer: _m0.Writer = _m0.Writer.create()): _m0.Writer {
    return writer;
  },

  decode(input: _m0.Reader | Uint8Array, length?: number): ListRolesRequest {
    const reader = input instanceof _m0.Reader ? input : _m0.Reader.create(input);
    let end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseListRolesRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skipType(tag & 7);
    }
    return message;
  },

  create(base?: DeepPartial<ListRolesRequest>): ListRolesRequest {
    return ListRolesRequest.fromPartial(base ?? {});
  },

  fromPartial(_: DeepPartial<ListRolesRequest>): ListRolesRequest {
    const message = createBaseListRolesRequest();
    return message;
  },
};

function createBaseListRolesResponse(): ListRolesResponse {
  return { roles: [] };
}

export const ListRolesResponse = {
  encode(message: ListRolesResponse, writer: _m0.Writer = _m0.Writer.create()): _m0.Writer {
    for (const v of message.roles) {
      Role.encode(v!, writer.uint32(10).fork()).ldelim();
    }
    return writer;
  },

  decode(input: _m0.Reader | Uint8Array, length?: number): ListRolesResponse {
    const reader = input instanceof _m0.Reader ? input : _m0.Reader.create(input);
    let end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseListRolesResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1:
          if (tag !== 10) {
            break;
          }

          message.roles.push(Role.decode(reader, reader.uint32()));
          continue;
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skipType(tag & 7);
    }
    return message;
  },

  create(base?: DeepPartial<ListRolesResponse>): ListRolesResponse {
    return ListRolesResponse.fromPartial(base ?? {});
  },

  fromPartial(object: DeepPartial<ListRolesResponse>): ListRolesResponse {
    const message = createBaseListRolesResponse();
    message.roles = object.roles?.map((e) => Role.fromPartial(e)) || [];
    return message;
  },
};

function createBaseUpsertRoleRequest(): UpsertRoleRequest {
  return { role: undefined };
}

export const UpsertRoleRequest = {
  encode(message: UpsertRoleRequest, writer: _m0.Writer = _m0.Writer.create()): _m0.Writer {
    if (message.role !== undefined) {
      Role.encode(message.role, writer.uint32(10).fork()).ldelim();
    }
    return writer;
  },

  decode(input: _m0.Reader | Uint8Array, length?: number): UpsertRoleRequest {
    const reader = input instanceof _m0.Reader ? input : _m0.Reader.create(input);
    let end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseUpsertRoleRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1:
          if (tag !== 10) {
            break;
          }

          message.role = Role.decode(reader, reader.uint32());
          continue;
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skipType(tag & 7);
    }
    return message;
  },

  create(base?: DeepPartial<UpsertRoleRequest>): UpsertRoleRequest {
    return UpsertRoleRequest.fromPartial(base ?? {});
  },

  fromPartial(object: DeepPartial<UpsertRoleRequest>): UpsertRoleRequest {
    const message = createBaseUpsertRoleRequest();
    message.role = (object.role !== undefined && object.role !== null) ? Role.fromPartial(object.role) : undefined;
    return message;
  },
};

function createBaseUpsertRoleResponse(): UpsertRoleResponse {
  return { role: undefined };
}

export const UpsertRoleResponse = {
  encode(message: UpsertRoleResponse, writer: _m0.Writer = _m0.Writer.create()): _m0.Writer {
    if (message.role !== undefined) {
      Role.encode(message.role, writer.uint32(10).fork()).ldelim();
    }
    return writer;
  },

  decode(input: _m0.Reader | Uint8Array, length?: number): UpsertRoleResponse {
    const reader = input instanceof _m0.Reader ? input : _m0.Reader.create(input);
    let end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseUpsertRoleResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1:
          if (tag !== 10) {
            break;
          }

          message.role = Role.decode(reader, reader.uint32());
          continue;
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skipType(tag & 7);
    }
    return message;
  },

  create(base?: DeepPartial<UpsertRoleResponse>): UpsertRoleResponse {
    return UpsertRoleResponse.fromPartial(base ?? {});
  },

  fromPartial(object: DeepPartial<UpsertRoleResponse>): UpsertRoleResponse {
    const message = createBaseUpsertRoleResponse();
    message.role = (object.role !== undefined && object.role !== null) ? Role.fromPartial(object.role) : undefined;
    return message;
  },
};

function createBaseDeleteRoleRequest(): DeleteRoleRequest {
  return { id: 0 };
}

export const DeleteRoleRequest = {
  encode(message: DeleteRoleRequest, writer: _m0.Writer = _m0.Writer.create()): _m0.Writer {
    if (message.id !== 0) {
      writer.uint32(8).int64(message.id);
    }
    return writer;
  },

  decode(input: _m0.Reader | Uint8Array, length?: number): DeleteRoleRequest {
    const reader = input instanceof _m0.Reader ? input : _m0.Reader.create(input);
    let end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseDeleteRoleRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1:
          if (tag !== 8) {
            break;
          }

          message.id = longToNumber(reader.int64() as Long);
          continue;
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skipType(tag & 7);
    }
    return message;
  },

  create(base?: DeepPartial<DeleteRoleRequest>): DeleteRoleRequest {
    return DeleteRoleRequest.fromPartial(base ?? {});
  },

  fromPartial(object: DeepPartial<DeleteRoleRequest>): DeleteRoleRequest {
    const message = createBaseDeleteRoleRequest();
    message.id = object.id ?? 0;
    return message;
  },
};

function createBaseDeleteRoleResponse(): DeleteRoleResponse {
  return {};
}

export const DeleteRoleResponse = {
  encode(_: DeleteRoleResponse, writer: _m0.Writer = _m0.Writer.create()): _m0.Writer {
    return writer;
  },

  decode(input: _m0.Reader | Uint8Array, length?: number): DeleteRoleResponse {
    const reader = input instanceof _m0.Reader ? input : _m0.Reader.create(input);
    let end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseDeleteRoleResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skipType(tag & 7);
    }
    return message;
  },

  create(base?: DeepPartial<DeleteRoleResponse>): DeleteRoleResponse {
    return DeleteRoleResponse.fromPartial(base ?? {});
  },

  fromPartial(_: DeepPartial<DeleteRoleResponse>): DeleteRoleResponse {
    const message = createBaseDeleteRoleResponse();
    return message;
  },
};

function createBaseGetUserAccessRequest(): GetUserAccessRequest {
  return { userId: 0 };
}

export const GetUserAccessRequest = {
  encode(message: GetUserAccessRequest, writer: _m0.Writer = _m0.Writer.create()): _m0.Writer {
    if (message.userId !== 0) {
      writer.uint32(8).int64(message.userId);
    }
    return writer;
  },

  decode(input: _m0.Reader | Uint8Array, length?: number): GetUserAccessRequest {
    const reader = input instanceof _m0.Reader ? input : _m0.Reader.create(input);
    let end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetUserAccessRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1:
          if (tag !== 8) {
            break;
          }

          message.userId = longToNumber(reader.int64() as Long);
          continue;
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skipType(tag & 7);
    }
    return message;
  },

  create(base?: DeepPartial<GetUserAccessRequest>): GetUserAccessRequest {
    return GetUserAccessRequest.fromPartial(base ?? {});
  },

  fromPartial(object: DeepPartial<GetUserAccessRequest>): GetUserAccessRequest {
    const message = createBaseGetUserAccessRequest();
    message.userId = object.userId ?? 0;
    return message;
  },
};

function createBaseGetUserAccessResponse(): GetUserAccessResponse {
  return { roleIds: [] };
}

export const GetUserAccessResponse = {
  encode(message: GetUserAccessResponse, writer: _m0.Writer = _m0.Writer.create()): _m0.Writer {
    writer.uint32(10).fork();
    for (const v of message.roleIds) {
      writer.int64(v);
    }
    writer.ldelim();
    return writer;
  },

  decode(input: _m0.Reader | Uint8Array, length?: number): GetUserAccessResponse {
    const reader = input instanceof _m0.Reader ? input : _m0.Reader.create(input);
    let end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetUserAccessResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1:
          if (tag === 8) {
            message.roleIds.push(longToNumber(reader.int64() as Long));

            continue;
          }

          if (tag === 10) {
            const end2 = reader.uint32() + reader.pos;
            while (reader.pos < end2) {
              message.roleIds.push(longToNumber(reader.int64() as Long));
            }

            continue;
          }

          break;
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skipType(tag & 7);
    }
    return message;
  },

  create(base?: DeepPartial<GetUserAccessResponse>): GetUserAccessResponse {
    return GetUserAccessResponse.fromPartial(base ?? {});
  },

  fromPartial(object: DeepPartial<GetUserAccessResponse>): GetUserAccessResponse {
    const message = createBaseGetUserAccessResponse();
    message.roleIds = object.roleIds?.map((e) => e) || [];
    return message;
  },
};

function createBaseUpdateUserAccessRequest(): UpdateUserAccessRequest {
  return { userId: 0, roleIds: [] };
}

export const UpdateUserAccessRequest = {
  encode(message: UpdateUserAccessRequest, writer: _m0.Writer = _m0.Writer.create()): _m0.Writer {
    if (message.userId !== 0) {
      writer.uint32(8).int64(message.userId);
    }
    writer.uint32(18).fork();
    for (const v of message.roleIds) {
      writer.int64(v);
    }
    writer.ldelim();
    return writer;
  },

  decode(input: _m0.Reader | Uint8Array, length?: number): UpdateUserAccessRequest {
    const reader = input instanceof _m0.Reader ? input : _m0.Reader.create(input);
    let end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseUpdateUserAccessRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1:
          if (tag !== 8) {
            break;
          }

          message.userId = longToNumber(reader.int64() as Long);
          continue;
        case 2:
          if (tag === 16) {
            message.roleIds.push(longToNumber(reader.int64() as Long));

            continue;
          }

          if (tag === 18) {
            const end2 = reader.uint32() + reader.pos;
            while (reader.pos < end2) {
              message.roleIds.push(longToNumber(reader.int64() as Long));
            }

            continue;
          }

          break;
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skipType(tag & 7);
    }
    return message;
  },

  create(base?: DeepPartial<UpdateUserAccessRequest>): UpdateUserAccessRequest {
    return UpdateUserAccessRequest.fromPartial(base ?? {});
  },

  fromPartial(object: DeepPartial<UpdateUserAccessRequest>): UpdateUserAccessRequest {
    const message = createBaseUpdateUserAccessRequest();
    message.userId = object.userId ?? 0;
    message.roleIds = object.roleIds?.map((e) => e) || [];
    return message;
  },
};

function createBaseUpdateUserAccessResponse(): UpdateUserAccessResponse {
  return { roleIds: [] };
}

export const UpdateUserAccessResponse = {
  encode(message: UpdateUserAccessResponse, writer: _m0.Writer = _m0.Writer.create()): _m0.Writer {
    writer.uint32(10).fork();
    for (const v of message.roleIds) {
      writer.int64(v);
    }
    writer.ldelim();
    return writer;
  },

  decode(input: _m0.Reader | Uint8Array, length?: number): UpdateUserAccessResponse {
    const reader = input instanceof _m0.Reader ? input : _m0.Reader.create(input);
    let end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseUpdateUserAccessResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1:
          if (tag === 8) {
            message.roleIds.push(longToNumber(reader.int64() as Long));

            continue;
          }

          if (tag === 10) {
            const end2 = reader.uint32() + reader.pos;
            while (reader.pos < end2) {
              message.roleIds.push(longToNumber(reader.int64() as Long));
            }

            continue;
          }

          break;
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skipType(tag & 7);
    }
    return message;
  },

  create(base?: DeepPartial<UpdateUserAccessResponse>): UpdateUserAccessResponse {
    return UpdateUserAccessResponse.fromPartial(base ?? {});
  },

  fromPartial(object: DeepPartial<UpdateUserAccessResponse>): UpdateUserAccessResponse {
    const message = createBaseUpdateUserAccessResponse();
    message.roleIds = object.roleIds?.map((e) => e) || [];
    return message;
  },
};

export type RbacServiceDefinition = typeof RbacServiceDefinition;
export const RbacServiceDefinition = {
  name: "RbacService",
  fullName: "boilerplate.api.v1.RbacService",
  methods: {
    getCurrentPermissionContext: {
      name: "GetCurrentPermissionContext",
      requestType: GetCurrentPermissionContextRequest,
      requestStream: false,
      responseType: GetCurrentPermissionContextResponse,
      responseStream: false,
      options: {
        _unknownFields: {
          578365826: [
            new Uint8Array([
              41,
              18,
              39,
              47,
              97,
              112,
              105,
              47,
              118,
              49,
              47,
              114,
              98,
              97,
              99,
              47,
              99,
              117,
              114,
              114,
              101,
              110,
              116,
              45,
              112,
              101,
              114,
              109,
              105,
              115,
              115,
              105,
              111,
              110,
              45,
              99,
              111,
              110,
              116,
              101,
              120,
              116,
            ]),
          ],
        },
      },
    },
    listRoles: {
      name: "ListRoles",
      requestType: ListRolesRequest,
      requestStream: false,
      responseType: ListRolesResponse,
      responseStream: false,
      options: {
        _unknownFields: {
          578365826: [
            new Uint8Array([
              20,
              18,
              18,
              47,
              97,
              112,
              105,
              47,
              118,
              49,
              47,
              114,
              98,
              97,
              99,
              47,
              114,
              111,
              108,
              101,
              115,
            ]),
          ],
        },
      },
    },
    upsertRole: {
      name: "UpsertRole",
      requestType: UpsertRoleRequest,
      requestStream: false,
      responseType: UpsertRoleResponse,
      responseStream: false,
      options: {
        _unknownFields: {
          578365826: [
            new Uint8Array([
              23,
              58,
              1,
              42,
              34,
              18,
              47,
              97,
              112,
              105,
              47,
              118,
              49,
              47,
              114,
              98,
              97,
              99,
              47,
              114,
              111,
              108,
              101,
              115,
            ]),
          ],
        },
      },
    },
    deleteRole: {
      name: "DeleteRole",
      requestType: DeleteRoleRequest,
      requestStream: false,
      responseType: DeleteRoleResponse,
      responseStream: false,
      options: {
        _unknownFields: {
          578365826: [
            new Uint8Array([
              25,
              42,
              23,
              47,
              97,
              112,
              105,
              47,
              118,
              49,
              47,
              114,
              98,
              97,
              99,
              47,
              114,
              111,
              108,
              101,
              115,
              47,
              123,
              105,
              100,
              125,
            ]),
          ],
        },
      },
    },
    getUserAccess: {
      name: "GetUserAccess",
      requestType: GetUserAccessRequest,
      requestStream: false,
      responseType: GetUserAccessResponse,
      responseStream: false,
      options: {
        _unknownFields: {
          578365826: [
            new Uint8Array([
              37,
              18,
              35,
              47,
              97,
              112,
              105,
              47,
              118,
              49,
              47,
              114,
              98,
              97,
              99,
              47,
              117,
              115,
              101,
              114,
              115,
              47,
              123,
              117,
              115,
              101,
              114,
              95,
              105,
              100,
              125,
              47,
              97,
              99,
              99,
              101,
              115,
              115,
            ]),
          ],
        },
      },
    },
    updateUserAccess: {
      name: "UpdateUserAccess",
      requestType: UpdateUserAccessRequest,
      requestStream: false,
      responseType: UpdateUserAccessResponse,
      responseStream: false,
      options: {
        _unknownFields: {
          578365826: [
            new Uint8Array([
              40,
              58,
              1,
              42,
              26,
              35,
              47,
              97,
              112,
              105,
              47,
              118,
              49,
              47,
              114,
              98,
              97,
              99,
              47,
              117,
              115,
              101,
              114,
              115,
              47,
              123,
              117,
              115,
              101,
              114,
              95,
              105,
              100,
              125,
              47,
              97,
              99,
              99,
              101,
              115,
              115,
            ]),
          ],
        },
      },
    },
  },
} as const;

declare const self: any | undefined;
declare const window: any | undefined;
declare const global: any | undefined;
const tsProtoGlobalThis: any = (() => {
  if (typeof globalThis !== "undefined") {
    return globalThis;
  }
  if (typeof self !== "undefined") {
    return self;
  }
  if (typeof window !== "undefined") {
    return window;
  }
  if (typeof global !== "undefined") {
    return global;
  }
  throw "Unable to locate global object";
})();

type Builtin = Date | Function | Uint8Array | string | number | boolean | undefined;

export type DeepPartial<T> = T extends Builtin ? T
  : T extends Array<infer U> ? Array<DeepPartial<U>> : T extends ReadonlyArray<infer U> ? ReadonlyArray<DeepPartial<U>>
  : T extends {} ? { [K in keyof T]?: DeepPartial<T[K]> }
  : Partial<T>;

function longToNumber(long: Long): number {
  if (long.gt(Number.MAX_SAFE_INTEGER)) {
    throw new tsProtoGlobalThis.Error("Value is larger than Number.MAX_SAFE_INTEGER");
  }
  return long.toNumber();
}

if (_m0.util.Long !== Long) {
  _m0.util.Long = Long as any;
  _m0.configure();
}
