import { useStats, useIssues, usePullRequests } from '../hooks/useAPI';

export function Dashboard() {
  const { data: stats, loading: statsLoading, error: statsError } = useStats();
  const { data: issues, loading: issuesLoading } = useIssues({ limit: 5 });
  const { data: prs, loading: prsLoading } = usePullRequests({ limit: 5 });

  if (statsError) {
    return (
      <div className="p-4">
        <div className="bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 rounded-lg p-4">
          <p className="text-sm text-red-800 dark:text-red-200">
            Error connecting to API: {statsError}
          </p>
          <p className="text-xs text-red-600 dark:text-red-400 mt-2">
            Make sure the API server is running: <code>./caravela serve</code>
          </p>
        </div>
      </div>
    );
  }

  return (
    <div className="p-4 space-y-4">
      {/* Stats Overview */}
      <div className="text-sm font-medium text-gray-700 dark:text-gray-300 mb-3">
        Dashboard
      </div>

      {statsLoading ? (
        <div className="text-sm text-gray-600 dark:text-gray-400">Loading stats...</div>
      ) : (
        <div className="grid grid-cols-2 gap-3">
          <div className="bg-blue-50 dark:bg-blue-900/20 border border-blue-200 dark:border-blue-800 rounded-lg p-3">
            <div className="text-2xl font-bold text-blue-900 dark:text-blue-100">
              {stats?.issues || 0}
            </div>
            <div className="text-xs text-blue-700 dark:text-blue-300">Issues</div>
          </div>

          <div className="bg-purple-50 dark:bg-purple-900/20 border border-purple-200 dark:border-purple-800 rounded-lg p-3">
            <div className="text-2xl font-bold text-purple-900 dark:text-purple-100">
              {stats?.pull_requests || 0}
            </div>
            <div className="text-xs text-purple-700 dark:text-purple-300">Pull Requests</div>
          </div>

          <div className="bg-green-50 dark:bg-green-900/20 border border-green-200 dark:border-green-800 rounded-lg p-3">
            <div className="text-2xl font-bold text-green-900 dark:text-green-100">
              {stats?.work_items || 0}
            </div>
            <div className="text-xs text-green-700 dark:text-green-300">Work Items</div>
          </div>

          <div className="bg-orange-50 dark:bg-orange-900/20 border border-orange-200 dark:border-orange-800 rounded-lg p-3">
            <div className="text-2xl font-bold text-orange-900 dark:text-orange-100">
              {stats?.unread_notifications || 0}
            </div>
            <div className="text-xs text-orange-700 dark:text-orange-300">Unread</div>
          </div>
        </div>
      )}

      {/* Recent Issues */}
      <div className="mt-6">
        <div className="text-sm font-medium text-gray-700 dark:text-gray-300 mb-3">
          Recent Issues
        </div>
        
        {issuesLoading ? (
          <div className="text-sm text-gray-600 dark:text-gray-400">Loading issues...</div>
        ) : issues && issues.data.length > 0 ? (
          <div className="space-y-2">
            {issues.data.map((issue) => (
              <div
                key={issue.id}
                className="bg-gray-50 dark:bg-gray-800 border border-gray-200 dark:border-gray-700 rounded-lg p-3 hover:bg-gray-100 dark:hover:bg-gray-750 transition-colors"
              >
                <div className="flex items-start justify-between">
                  <div className="flex-1 min-w-0">
                    <div className="text-sm font-medium text-gray-900 dark:text-gray-100 truncate">
                      {issue.title}
                    </div>
                    <div className="flex items-center mt-1 space-x-2">
                      <span className="text-xs text-gray-600 dark:text-gray-400">
                        {issue.source}
                      </span>
                      <span
                        className={`inline-flex items-center px-2 py-0.5 rounded text-xs font-medium ${
                          issue.status === 'open'
                            ? 'bg-green-100 dark:bg-green-900 text-green-800 dark:text-green-200'
                            : 'bg-gray-100 dark:bg-gray-900 text-gray-800 dark:text-gray-200'
                        }`}
                      >
                        {issue.status}
                      </span>
                      {issue.priority && (
                        <span className="text-xs text-gray-600 dark:text-gray-400">
                          {issue.priority}
                        </span>
                      )}
                    </div>
                  </div>
                  {issue.author && (
                    <div className="ml-3 flex-shrink-0">
                      {issue.author.avatarUrl ? (
                        <img
                          src={issue.author.avatarUrl}
                          alt={issue.author.displayName || issue.author.username}
                          className="w-6 h-6 rounded-full"
                        />
                      ) : (
                        <div className="w-6 h-6 bg-gray-300 dark:bg-gray-600 rounded-full flex items-center justify-center">
                          <span className="text-xs text-gray-600 dark:text-gray-300">
                            {(issue.author.displayName || issue.author.username)
                              .charAt(0)
                              .toUpperCase()}
                          </span>
                        </div>
                      )}
                    </div>
                  )}
                </div>
              </div>
            ))}
          </div>
        ) : (
          <div className="text-sm text-gray-600 dark:text-gray-400 text-center py-4">
            No issues found
          </div>
        )}
      </div>

      {/* Recent Pull Requests */}
      <div className="mt-6">
        <div className="text-sm font-medium text-gray-700 dark:text-gray-300 mb-3">
          Recent Pull Requests
        </div>
        
        {prsLoading ? (
          <div className="text-sm text-gray-600 dark:text-gray-400">Loading pull requests...</div>
        ) : prs && prs.data.length > 0 ? (
          <div className="space-y-2">
            {prs.data.map((pr) => (
              <div
                key={pr.id}
                className="bg-gray-50 dark:bg-gray-800 border border-gray-200 dark:border-gray-700 rounded-lg p-3 hover:bg-gray-100 dark:hover:bg-gray-750 transition-colors"
              >
                <div className="flex items-start justify-between">
                  <div className="flex-1 min-w-0">
                    <div className="text-sm font-medium text-gray-900 dark:text-gray-100 truncate">
                      {pr.title}
                    </div>
                    <div className="flex items-center mt-1 space-x-2">
                      <span className="text-xs text-gray-600 dark:text-gray-400">
                        {pr.sourceBranch} → {pr.targetBranch}
                      </span>
                      <span
                        className={`inline-flex items-center px-2 py-0.5 rounded text-xs font-medium ${
                          pr.status === 'open'
                            ? 'bg-green-100 dark:bg-green-900 text-green-800 dark:text-green-200'
                            : pr.status === 'merged'
                            ? 'bg-purple-100 dark:bg-purple-900 text-purple-800 dark:text-purple-200'
                            : 'bg-gray-100 dark:bg-gray-900 text-gray-800 dark:text-gray-200'
                        }`}
                      >
                        {pr.status}
                      </span>
                    </div>
                  </div>
                  {pr.author && (
                    <div className="ml-3 flex-shrink-0">
                      {pr.author.avatarUrl ? (
                        <img
                          src={pr.author.avatarUrl}
                          alt={pr.author.displayName || pr.author.username}
                          className="w-6 h-6 rounded-full"
                        />
                      ) : (
                        <div className="w-6 h-6 bg-gray-300 dark:bg-gray-600 rounded-full flex items-center justify-center">
                          <span className="text-xs text-gray-600 dark:text-gray-300">
                            {(pr.author.displayName || pr.author.username)
                              .charAt(0)
                              .toUpperCase()}
                          </span>
                        </div>
                      )}
                    </div>
                  )}
                </div>
              </div>
            ))}
          </div>
        ) : (
          <div className="text-sm text-gray-600 dark:text-gray-400 text-center py-4">
            No pull requests found
          </div>
        )}
      </div>
    </div>
  );
}

