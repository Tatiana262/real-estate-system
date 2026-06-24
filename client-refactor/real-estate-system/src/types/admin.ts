
export type CampaignStrategy = 'SEARCH_NEW' | 'ACTUALIZE_ACTIVE' | 'ACTUALIZE_ARCHIVED';
export type TaskStatus = 'PENDING' | 'RUNNING' | 'COMPLETED' | 'FAILED';
export type TaskOrigin = 'SCHEDULED' | 'ON_DEMAND';

export interface Campaign {
  id: string;
  source: string;
  category: string;
  location: string;
  strategy: CampaignStrategy;
  interval_minutes: number;
  batch_size: number;
  is_active: boolean;
  last_run_at: string | null;
  next_run_at: string | null;
}

export interface TaskProgress {
  expected: number;
  new: number;
  updated: number;
  pinged: number;
  errors: number;
}

export interface Task {
  id: string;
  campaign_id: string | null;
  target_entity_id: string | null;
  origin: TaskOrigin;
  status: TaskStatus;
  progress: TaskProgress;
  created_at: string;
  updated_at: string;
  finished_at: string | null;
}

export interface CreateCampaignDTO {
  source: string;
  category: string;
  location: string;
  strategy: CampaignStrategy;
  interval_minutes: number;
  batch_size: number;
}