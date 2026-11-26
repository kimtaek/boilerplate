import {
  CallOptions, ClientError, ClientMiddlewareCall, createChannel,
  createClientFactory, FetchTransport, Metadata, Status,
} from 'nice-grpc-web';
import { AuthServiceDefinition } from './types/proto/api/v1/auth_service';
import { UserServiceDefinition } from './types/proto/api/v1/user_service';
import { RbacServiceDefinition } from './types/proto/api/v1/rbac_service';

export const TOKEN_KEY = 'boilerplate.token';
export const SESSION_CLEARED = 'boilerplate:session-cleared';

export function clearToken() {
  localStorage.removeItem(TOKEN_KEY);
  window.dispatchEvent(new Event(SESSION_CLEARED));
}

async function* authentication<Request, Response>(
  call: ClientMiddlewareCall<Request, Response>, options: CallOptions,
) {
  const token = localStorage.getItem(TOKEN_KEY);
  const metadata = Metadata(options.metadata);
  if (token) metadata.set('Authorization', `Bearer ${token}`);
  try {
    return yield* call.next(call.request, { ...options, metadata });
  } catch (error) {
    if (error instanceof ClientError && error.code === Status.UNAUTHENTICATED) {
      clearToken();
      if (window.location.pathname !== '/login') window.location.replace('/login');
    }
    throw error;
  }
}

const channel = createChannel(window.location.origin, FetchTransport({ credentials: 'same-origin' }));
const factory = createClientFactory().use(authentication);
export const authClient = factory.create(AuthServiceDefinition, channel);
export const userClient = factory.create(UserServiceDefinition, channel);
export const rbacClient = factory.create(RbacServiceDefinition, channel);

export function errorKey(error: unknown): string {
  if (error instanceof ClientError) {
    switch (error.code) {
      case Status.UNAUTHENTICATED: return 'errors.credentials';
      case Status.PERMISSION_DENIED: return 'errors.permission';
      case Status.ALREADY_EXISTS: return 'errors.duplicate';
      case Status.INVALID_ARGUMENT: return 'errors.invalid';
      case Status.FAILED_PRECONDITION: return 'errors.protected';
      case Status.NOT_FOUND: return 'errors.notFound';
      case Status.UNAVAILABLE: return 'errors.network';
    }
  }
  return 'errors.generic';
}
