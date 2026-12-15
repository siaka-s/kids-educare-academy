// Client of the Go API. Every call of the site goes through this file:
// no fetch() anywhere else. Field names match the API's JSON (snake_case).

// ---------- errors ----------

/** Message shown when the API cannot be reached at all. */
const NETWORK_MESSAGE =
  "We could not reach the server. Please check your connection, try again, or call us.";

/** An API call that failed, with a message ready to show to the visitor. */
export class ApiError extends Error {
  /** HTTP status; 0 when the server could not be reached. */
  readonly status: number;
  /** Message per form field ("email": "Please enter a valid email."), for 400. */
  readonly fields: Record<string, string>;

  constructor(status: number, message: string, fields: Record<string, string> = {}) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.fields = fields;
  }
}

// ---------- shared types ----------

export type ProgramId =
  | "infant"
  | "toddler"
  | "preschool"
  | "school_age"
  | "before_after_school"
  | "summer_camp";

export type PreferredTime = "morning" | "afternoon" | "no_preference";
export type TourStatus = "pending" | "confirmed" | "declined";

/** Every public form has the honeypot "website", left empty by humans. */
type Honeypot = { website?: string };

/** Answer of every public form. */
export type Received = { status: "received" };

// ---------- public forms ----------

export type TourRequestInput = Honeypot & {
  parent_name: string;
  email: string;
  phone: string;
  preferred_date: string; // "YYYY-MM-DD"
  preferred_time: PreferredTime;
  message?: string;
};

export type EnrollmentInput = Honeypot & {
  parent_name: string;
  email: string;
  phone: string;
  child_first_name: string;
  /** null: not chosen (the API then asks for it); 0: under 1 month. */
  child_age_months: number | null;
  program: ProgramId;
  desired_start_date: string; // "YYYY-MM-DD"
  message?: string;
};

export type ContactInput = Honeypot & {
  name: string;
  email: string;
  phone?: string;
  message: string;
};

export type ReviewInput = Honeypot & {
  author_name: string;
  /** 1 to 5; null: not chosen (the API then asks for it). */
  rating: number | null;
  comment: string;
};

export type PublicReview = {
  author_name: string;
  rating: number;
  comment: string;
  date: string; // "YYYY-MM-DD"
};

export type PublicReviews = {
  reviews: PublicReview[];
  count: number;
  average_rating: number;
};

// ---------- admin ----------

export type TourRequest = {
  id: number;
  parent_name: string;
  email: string;
  phone: string;
  preferred_date: string; // "YYYY-MM-DD"
  preferred_time: PreferredTime;
  message: string | null;
  status: TourStatus;
  confirmed_at: string | null; // Ohio time, e.g. "2027-01-15T10:30:00-05:00"
  created_at: string;
  updated_at: string;
};

export type TourList = { tours: TourRequest[]; total: number };

export type TourDecision =
  | { status: "confirmed"; confirmed_at: string } // "YYYY-MM-DDTHH:MM", Ohio time
  | { status: "declined" };

export type Admin = { username: string };

// ---------- transport ----------

/**
 * In the browser: a relative path, same site (/api/...). On the Next.js
 * server: the API's own address, since there is no "current site" there.
 */
function apiUrl(path: string): string {
  const base =
    typeof window === "undefined" ? (process.env.API_INTERNAL_URL ?? "http://localhost:8080") : "";
  return `${base}/api/v1${path}`;
}

type RequestOptions = {
  method?: "GET" | "POST" | "PATCH" | "DELETE";
  body?: unknown;
  signal?: AbortSignal;
};

async function request<T>(path: string, { method = "GET", body, signal }: RequestOptions = {}): Promise<T> {
  let response: Response;
  try {
    response = await fetch(apiUrl(path), {
      method,
      signal,
      // The API requires JSON on POST and PATCH (protection against CSRF).
      headers: body === undefined ? undefined : { "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
      // Sends the admin session cookie; same site only.
      credentials: "same-origin",
      cache: "no-store",
    });
  } catch (err) {
    if (err instanceof DOMException && err.name === "AbortError") throw err;
    throw new ApiError(0, NETWORK_MESSAGE);
  }

  // 204 No Content (logout): nothing to read.
  if (response.status === 204) return undefined as T;

  const data: unknown = await response.json().catch(() => null);
  if (!response.ok) {
    const payload = (data ?? {}) as { error?: unknown; fields?: unknown };
    const message =
      typeof payload.error === "string"
        ? payload.error
        : response.status === 429
          ? "Too many attempts. Please wait a few minutes and try again."
          : "Something went wrong. Please try again or call us.";
    const fields =
      payload.fields && typeof payload.fields === "object"
        ? (payload.fields as Record<string, string>)
        : {};
    throw new ApiError(response.status, message, fields);
  }
  return data as T;
}

// ---------- public API ----------

export const api = {
  health: () => request<{ status: string; database: string }>("/health"),

  submitTour: (input: TourRequestInput) => request<Received>("/tours", { method: "POST", body: input }),
  submitEnrollment: (input: EnrollmentInput) =>
    request<Received>("/enrollments", { method: "POST", body: input }),
  submitContact: (input: ContactInput) => request<Received>("/contact", { method: "POST", body: input }),
  submitReview: (input: ReviewInput) => request<Received>("/reviews", { method: "POST", body: input }),
  reviews: () => request<PublicReviews>("/reviews"),

  admin: {
    login: (username: string, password: string) =>
      request<Admin>("/admin/login", { method: "POST", body: { username, password } }),
    // JSON body required, like every POST.
    logout: () => request<void>("/admin/logout", { method: "POST", body: {} }),
    /** The signed-in admin; ApiError 401 when signed out. */
    me: () => request<Admin>("/admin/me"),

    tours: (query: { status?: TourStatus; limit?: number; offset?: number } = {}) => {
      const params = new URLSearchParams();
      if (query.status) params.set("status", query.status);
      if (query.limit !== undefined) params.set("limit", String(query.limit));
      if (query.offset !== undefined) params.set("offset", String(query.offset));
      const qs = params.toString();
      return request<TourList>(`/admin/tours${qs ? `?${qs}` : ""}`);
    },
    decideTour: (id: number, decision: TourDecision) =>
      request<TourRequest>(`/admin/tours/${id}`, { method: "PATCH", body: decision }),
  },
};
