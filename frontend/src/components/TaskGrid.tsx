"use client";

import { GetTaskResponse } from "@/gen/task/v1/task_pb";
import { DataGrid, GridRowsProp, GridColDef } from "@mui/x-data-grid";
import { jaJP } from "@mui/x-data-grid/locales";
import { createTheme, ThemeProvider } from "@mui/material/styles";
import { Button } from "@mui/material";

const theme = createTheme({}, jaJP);

interface Props {
  data: GetTaskResponse[];
  loading?: boolean;
  /** 削除処理
   * @param id タスクID
   */
  onDelete?: (id: bigint) => void;
}

const TaskGrid = ({ data, loading, onDelete }: Props) => {
  const rows: GridRowsProp = data.map((task) => ({
    id: task.taskId,
    taskId: task.taskId,
    title: task.title,
    description: task.description,
  }));

  const columns: GridColDef[] = [
    { field: "taskId", headerName: "タスクID", width: 150 },
    { field: "title", headerName: "タイトル", width: 200 },
    { field: "description", headerName: "内容", width: 300 },
    {
      field: "actions",
      headerName: "操作",
      width: 200,
      renderCell: (params) => (
        <Button
          variant="outlined"
          color="error"
          onClick={() => onDelete?.(params.row.id)}
        >
          削除
        </Button>
      ),
    },
  ];

  const handleDelete = (id: bigint) => {};

  return (
    <ThemeProvider theme={theme}>
      <div style={{ height: 500, width: "100%" }}>
        <DataGrid rows={rows} columns={columns} loading={loading} />
      </div>
    </ThemeProvider>
  );
};

export default TaskGrid;
