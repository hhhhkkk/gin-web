package task

import (
	"testing"
)

func TestNewTask(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		filepath string
		uid      int
		wantErr  bool
	}{
		{
			name:     "有效的任务",
			filename: "test.txt",
			filepath: "/path/to/test.txt",
			uid:      1,
			wantErr:  false,
		},
		{
			name:     "文件名为空",
			filename: "",
			filepath: "/path/to/test.txt",
			uid:      1,
			wantErr:  true,
		},
		{
			name:     "文件路径为空",
			filename: "test.txt",
			filepath: "",
			uid:      1,
			wantErr:  true,
		},
		{
			name:     "UID 为 0",
			filename: "test.txt",
			filepath: "/path/to/test.txt",
			uid:      0,
			wantErr:  true,
		},
		{
			name:     "UID 为负数",
			filename: "test.txt",
			filepath: "/path/to/test.txt",
			uid:      -1,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task, err := NewTask(tt.filename, tt.filepath, tt.uid)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewTask() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && task == nil {
				t.Error("NewTask() 返回的 task 为 nil")
			}
			if !tt.wantErr {
				if task.Filename() != tt.filename {
					t.Errorf("Filename() = %v, want %v", task.Filename(), tt.filename)
				}
				if task.Filepath() != tt.filepath {
					t.Errorf("Filepath() = %v, want %v", task.Filepath(), tt.filepath)
				}
				if task.UID() != tt.uid {
					t.Errorf("UID() = %v, want %v", task.UID(), tt.uid)
				}
			}
		})
	}
}

func TestTask_UpdateFilename(t *testing.T) {
	task, err := NewTask("old.txt", "/path/to/old.txt", 1)
	if err != nil {
		t.Fatalf("创建任务失败: %v", err)
	}

	tests := []struct {
		name        string
		newFilename string
		wantErr     bool
	}{
		{
			name:        "更新为有效文件名",
			newFilename: "new.txt",
			wantErr:     false,
		},
		{
			name:        "更新为空文件名",
			newFilename: "",
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := task.UpdateFilename(tt.newFilename)
			if (err != nil) != tt.wantErr {
				t.Errorf("UpdateFilename() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && task.Filename() != tt.newFilename {
				t.Errorf("Filename() = %v, want %v", task.Filename(), tt.newFilename)
			}
		})
	}
}
