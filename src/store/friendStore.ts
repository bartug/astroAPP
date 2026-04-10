import {create} from 'zustand';

interface Friend {
  id: string;
  requester_id: string;
  addressee_id: string;
  status: string;
  compatibility_score?: number;
  user: {
    id: string;
    display_name: string;
    avatar_url?: string;
  };
}

interface FriendState {
  friends: Friend[];
  pendingRequests: Friend[];
  isLoading: boolean;

  setFriends: (friends: Friend[]) => void;
  setPendingRequests: (requests: Friend[]) => void;
  addFriend: (friend: Friend) => void;
  removeFriend: (id: string) => void;
  setLoading: (loading: boolean) => void;
}

export const useFriendStore = create<FriendState>((set) => ({
  friends: [],
  pendingRequests: [],
  isLoading: false,

  setFriends: (friends) => set({friends, isLoading: false}),
  setPendingRequests: (pendingRequests) => set({pendingRequests}),
  addFriend: (friend) =>
    set((state) => ({friends: [...state.friends, friend]})),
  removeFriend: (id) =>
    set((state) => ({
      friends: state.friends.filter((f) => f.id !== id),
    })),
  setLoading: (isLoading) => set({isLoading}),
}));
