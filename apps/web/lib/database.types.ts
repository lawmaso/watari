export type Json =
    | string
    | number
    | boolean
    | null
    | { [key: string]: Json | undefined }
    | Json[]

export type Database = {
    public: {
        Tables: {
            scrape_entries: {
                Row: {
                    acceptance_rate: number
                    attempted: number
                    avg_points: number
                    avg_time_s: number
                    last_active: string
                    rank: number
                    scrape_id: number
                    solved: number
                    total_points: number
                    uid: number
                }
                Insert: {
                    acceptance_rate: number
                    attempted: number
                    avg_points: number
                    avg_time_s: number
                    last_active: string
                    rank: number
                    scrape_id: number
                    solved: number
                    total_points: number
                    uid: number
                }
                Update: {
                    acceptance_rate?: number
                    attempted?: number
                    avg_points?: number
                    avg_time_s?: number
                    last_active?: string
                    rank?: number
                    scrape_id?: number
                    solved?: number
                    total_points?: number
                    uid?: number
                }
                Relationships: [
                    {
                        foreignKeyName: "scrape_entries_scrape_id_fkey"
                        columns: ["scrape_id"]
                        isOneToOne: false
                        referencedRelation: "scrapes"
                        referencedColumns: ["scrape_id"]
                    },
                    {
                        foreignKeyName: "scrape_entries_uid_fkey"
                        columns: ["uid"]
                        isOneToOne: false
                        referencedRelation: "users"
                        referencedColumns: ["uid"]
                    },
                ]
            }
            scrape_failures: {
                Row: {
                    error: string
                    failed_at: string
                    failure_id: number
                    kind: Database["public"]["Enums"]["leaderboard"]
                    persist_attempts: number
                    scrape_attempts: number
                    stage: Database["public"]["Enums"]["scrape_stage"]
                }
                Insert: {
                    error: string
                    failed_at: string
                    failure_id?: never
                    kind: Database["public"]["Enums"]["leaderboard"]
                    persist_attempts: number
                    scrape_attempts: number
                    stage: Database["public"]["Enums"]["scrape_stage"]
                }
                Update: {
                    error?: string
                    failed_at?: string
                    failure_id?: never
                    kind?: Database["public"]["Enums"]["leaderboard"]
                    persist_attempts?: number
                    scrape_attempts?: number
                    stage?: Database["public"]["Enums"]["scrape_stage"]
                }
                Relationships: []
            }
            scrapes: {
                Row: {
                    duration_ms: number
                    kind: Database["public"]["Enums"]["leaderboard"]
                    period: string | null
                    persist_attempts: number
                    scrape_attempts: number
                    scrape_hash: string | null
                    scrape_id: number
                    scraped_at: string
                }
                Insert: {
                    duration_ms: number
                    kind: Database["public"]["Enums"]["leaderboard"]
                    period?: string | null
                    persist_attempts?: number
                    scrape_attempts?: number
                    scrape_hash?: string | null
                    scrape_id?: never
                    scraped_at: string
                }
                Update: {
                    duration_ms?: number
                    kind?: Database["public"]["Enums"]["leaderboard"]
                    period?: string | null
                    persist_attempts?: number
                    scrape_attempts?: number
                    scrape_hash?: string | null
                    scrape_id?: never
                    scraped_at?: string
                }
                Relationships: []
            }
            users: {
                Row: {
                    member_since: string | null
                    uid: number
                    username: string
                }
                Insert: {
                    member_since?: string | null
                    uid: number
                    username: string
                }
                Update: {
                    member_since?: string | null
                    uid?: number
                    username?: string
                }
                Relationships: []
            }
        }
        Views: {
            [_ in never]: never
        }
        Functions: {
            assert_leaderboard_scope: {
                Args: {
                    p_kind: Database["public"]["Enums"]["leaderboard"]
                    p_period: string
                }
                Returns: undefined
            }
            assert_metric: { Args: { p_metric: string }; Returns: undefined }
            compute_scrape_hash: {
                Args: { p_scrape_id: number }
                Returns: string
            }
            entry_metric: {
                Args: {
                    e: Database["public"]["Tables"]["scrape_entries"]["Row"]
                    p_metric: string
                }
                Returns: number
            }
            leaderboard_diff: {
                Args: { p_curr: number; p_prev: number }
                Returns: {
                    acceptance_rate: number
                    attempted: number
                    avg_points: number
                    avg_time_s: number
                    last_active: string
                    member_since: string
                    prev_acceptance_rate: number
                    prev_attempted: number
                    prev_avg_points: number
                    prev_avg_time_s: number
                    prev_last_active: string
                    prev_rank: number
                    prev_solved: number
                    prev_total_points: number
                    rank: number
                    solved: number
                    status: string
                    total_points: number
                    uid: number
                    username: string
                }[]
            }
            leaderboard_periods: {
                Args: never
                Returns: {
                    first_at: string
                    kind: Database["public"]["Enums"]["leaderboard"]
                    last_at: string
                    period: string
                    scrapes: number
                }[]
            }
            leaderboard_series: {
                Args: {
                    p_bucket?: string
                    p_from: string
                    p_kind: Database["public"]["Enums"]["leaderboard"]
                    p_metric: string
                    p_period: string
                    p_to: string
                }
                Returns: {
                    bucket: string
                    max: number
                    mean: number
                    median: number
                    min: number
                    p10: number
                    p25: number
                    p75: number
                    p90: number
                    players: number
                    scrape_id: number
                    scraped_at: string
                    top1_points: number
                    top10_points: number
                    top25_points: number
                    top50_points: number
                }[]
            }
            metric_histogram: {
                Args: {
                    p_bins?: number
                    p_curr: number
                    p_metric: string
                    p_prev: number
                }
                Returns: {
                    bin: number
                    hi: number
                    lo: number
                    n_now: number
                    n_then: number
                }[]
            }
            metric_summary: {
                Args: { p_curr: number; p_metric: string; p_prev: number }
                Returns: {
                    max: number
                    mean: number
                    median: number
                    min: number
                    n: number
                    p10: number
                    p25: number
                    p75: number
                    p90: number
                    side: string
                    stddev: number
                }[]
            }
            resolve_bucket: {
                Args: { p_bucket: string; p_from: string; p_to: string }
                Returns: string
            }
            resolve_scrape_pair: {
                Args: {
                    p_at?: string
                    p_kind: Database["public"]["Enums"]["leaderboard"]
                    p_period: string
                    p_vs?: string
                    p_vs_at?: string
                }
                Returns: {
                    curr_at: string
                    curr_id: number
                    fallback: boolean
                    period: string
                    prev_at: string
                    prev_id: number
                }[]
            }
            user_profile: {
                Args: { p_uid: number }
                Returns: {
                    first_seen: string
                    global_scrapes: number
                    last_seen: string
                    member_since: string
                    monthly_scrapes: number
                    uid: number
                    username: string
                }[]
            }
            users_history: {
                Args: {
                    p_bucket?: string
                    p_from: string
                    p_kind: Database["public"]["Enums"]["leaderboard"]
                    p_period: string
                    p_to: string
                    p_uids: number[]
                }
                Returns: {
                    acceptance_rate: number
                    attempted: number
                    avg_points: number
                    avg_time_s: number
                    bucket: string
                    last_active: string
                    leaderboard_size: number
                    present: boolean
                    rank: number
                    scrape_id: number
                    scraped_at: string
                    solved: number
                    total_points: number
                    uid: number
                }[]
            }
        }
        Enums: {
            leaderboard: "monthly" | "global"
            scrape_stage: "scrape" | "persist"
        }
        CompositeTypes: {
            [_ in never]: never
        }
    }
}

type DatabaseWithoutInternals = Omit<Database, "__InternalSupabase">

type DefaultSchema = DatabaseWithoutInternals[Extract<keyof Database, "public">]

export type Tables<
    DefaultSchemaTableNameOrOptions extends
        | keyof (DefaultSchema["Tables"] & DefaultSchema["Views"])
        | { schema: keyof DatabaseWithoutInternals },
    TableName extends (DefaultSchemaTableNameOrOptions extends {
        schema: keyof DatabaseWithoutInternals
    }
        ? keyof (DatabaseWithoutInternals[DefaultSchemaTableNameOrOptions["schema"]]["Tables"] &
              DatabaseWithoutInternals[DefaultSchemaTableNameOrOptions["schema"]]["Views"])
        : never) = never,
> = DefaultSchemaTableNameOrOptions extends {
    schema: keyof DatabaseWithoutInternals
}
    ? (DatabaseWithoutInternals[DefaultSchemaTableNameOrOptions["schema"]]["Tables"] &
          DatabaseWithoutInternals[DefaultSchemaTableNameOrOptions["schema"]]["Views"])[TableName] extends {
          Row: infer R
      }
        ? R
        : never
    : DefaultSchemaTableNameOrOptions extends keyof (DefaultSchema["Tables"] &
            DefaultSchema["Views"])
      ? (DefaultSchema["Tables"] &
            DefaultSchema["Views"])[DefaultSchemaTableNameOrOptions] extends {
            Row: infer R
        }
          ? R
          : never
      : never

export type TablesInsert<
    DefaultSchemaTableNameOrOptions extends
        | keyof DefaultSchema["Tables"]
        | { schema: keyof DatabaseWithoutInternals },
    TableName extends (DefaultSchemaTableNameOrOptions extends {
        schema: keyof DatabaseWithoutInternals
    }
        ? keyof DatabaseWithoutInternals[DefaultSchemaTableNameOrOptions["schema"]]["Tables"]
        : never) = never,
> = DefaultSchemaTableNameOrOptions extends {
    schema: keyof DatabaseWithoutInternals
}
    ? DatabaseWithoutInternals[DefaultSchemaTableNameOrOptions["schema"]]["Tables"][TableName] extends {
          Insert: infer I
      }
        ? I
        : never
    : DefaultSchemaTableNameOrOptions extends keyof DefaultSchema["Tables"]
      ? DefaultSchema["Tables"][DefaultSchemaTableNameOrOptions] extends {
            Insert: infer I
        }
          ? I
          : never
      : never

export type TablesUpdate<
    DefaultSchemaTableNameOrOptions extends
        | keyof DefaultSchema["Tables"]
        | { schema: keyof DatabaseWithoutInternals },
    TableName extends (DefaultSchemaTableNameOrOptions extends {
        schema: keyof DatabaseWithoutInternals
    }
        ? keyof DatabaseWithoutInternals[DefaultSchemaTableNameOrOptions["schema"]]["Tables"]
        : never) = never,
> = DefaultSchemaTableNameOrOptions extends {
    schema: keyof DatabaseWithoutInternals
}
    ? DatabaseWithoutInternals[DefaultSchemaTableNameOrOptions["schema"]]["Tables"][TableName] extends {
          Update: infer U
      }
        ? U
        : never
    : DefaultSchemaTableNameOrOptions extends keyof DefaultSchema["Tables"]
      ? DefaultSchema["Tables"][DefaultSchemaTableNameOrOptions] extends {
            Update: infer U
        }
          ? U
          : never
      : never

export type Enums<
    DefaultSchemaEnumNameOrOptions extends
        | keyof DefaultSchema["Enums"]
        | { schema: keyof DatabaseWithoutInternals },
    EnumName extends (DefaultSchemaEnumNameOrOptions extends {
        schema: keyof DatabaseWithoutInternals
    }
        ? keyof DatabaseWithoutInternals[DefaultSchemaEnumNameOrOptions["schema"]]["Enums"]
        : never) = never,
> = DefaultSchemaEnumNameOrOptions extends {
    schema: keyof DatabaseWithoutInternals
}
    ? DatabaseWithoutInternals[DefaultSchemaEnumNameOrOptions["schema"]]["Enums"][EnumName]
    : DefaultSchemaEnumNameOrOptions extends keyof DefaultSchema["Enums"]
      ? DefaultSchema["Enums"][DefaultSchemaEnumNameOrOptions]
      : never

export type CompositeTypes<
    PublicCompositeTypeNameOrOptions extends
        | keyof DefaultSchema["CompositeTypes"]
        | { schema: keyof DatabaseWithoutInternals },
    CompositeTypeName extends (PublicCompositeTypeNameOrOptions extends {
        schema: keyof DatabaseWithoutInternals
    }
        ? keyof DatabaseWithoutInternals[PublicCompositeTypeNameOrOptions["schema"]]["CompositeTypes"]
        : never) = never,
> = PublicCompositeTypeNameOrOptions extends {
    schema: keyof DatabaseWithoutInternals
}
    ? DatabaseWithoutInternals[PublicCompositeTypeNameOrOptions["schema"]]["CompositeTypes"][CompositeTypeName]
    : PublicCompositeTypeNameOrOptions extends keyof DefaultSchema["CompositeTypes"]
      ? DefaultSchema["CompositeTypes"][PublicCompositeTypeNameOrOptions]
      : never

export const Constants = {
    public: {
        Enums: {
            leaderboard: ["monthly", "global"],
            scrape_stage: ["scrape", "persist"],
        },
    },
} as const
