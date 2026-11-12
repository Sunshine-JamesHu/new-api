package relay

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOfficialVideoTaskViewUsesPublicTaskID(t *testing.T) {
	for _, tc := range []struct {
		name string
		data string
		want string
	}{
		{
			name: common.TaskOfficialProviderHappyHorse,
			data: `{"output":{"task_id":"upstream_task","task_status":"SUCCEEDED","video_url":"https://example.com/result.mp4"}}`,
			want: `{"output":{"task_id":"task_public","task_status":"SUCCEEDED","video_url":"https://example.com/result.mp4"}}`,
		},
		{
			name: common.TaskOfficialProviderDoubao,
			data: `{"id":"upstream_task","status":"succeeded","content":{"video_url":"https://example.com/result.mp4"}}`,
			want: `{"id":"task_public","status":"succeeded","content":{"video_url":"https://example.com/result.mp4"}}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			task := &model.Task{
				TaskID:      "task_public",
				Status:      model.TaskStatusSuccess,
				Data:        []byte(tc.data),
				PrivateData: model.TaskPrivateData{UpstreamTaskID: "upstream_task"},
			}
			view, err := service.BuildTaskPluginView(task)
			require.NoError(t, err)
			assert.Equal(t, "task_public", view.TaskID)
			assert.Equal(t, string(model.TaskStatusSuccess), view.Status)
			data, err := common.Marshal(view.Data)
			require.NoError(t, err)
			assert.JSONEq(t, tc.want, string(data))
			assert.JSONEq(t, tc.data, string(task.Data), "presentation must preserve the stored upstream snapshot")
		})
	}
}
