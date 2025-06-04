function App() {
  return (
    <div className="min-h-screen bg-gray-900 p-8">
      <div className="w-96 max-w-md">
        <div className="text-lg font-bold mb-6 text-teal-400">
          Workflow Automation
        </div>

        {/* First workflow */}
        <div className="bg-gray-800 p-4 rounded-lg mb-4 hover:bg-gray-700 transition-colors">
          <div className="text-sm font-medium text-white mb-1">
            When: New GitHub PR
          </div>
          <div className="text-sm text-gray-400">
            Then: Create Jira task
          </div>
        </div>

        {/* Second workflow */}
        <div className="bg-gray-800 p-4 rounded-lg hover:bg-gray-700 transition-colors">
          <div className="text-sm font-medium text-white mb-1">
            When: Calendar event created
          </div>
          <div className="text-sm text-gray-400">
            Then: Notify Slack channel
          </div>
        </div>
      </div>
    </div>
  );
}

export default App;