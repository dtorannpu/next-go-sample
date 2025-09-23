"use client";

import { GetTaskResponse } from "@/gen/task/v1/task_pb";
import { DataGrid, GridRowsProp, GridColDef } from "@mui/x-data-grid";
import { jaJP } from "@mui/x-data-grid/locales";
import { createTheme, ThemeProvider } from "@mui/material/styles";

const theme = createTheme({}, jaJP);

const columns: GridColDef[] = [
  { field: "taskId", headerName: "タスクID", width: 150 },
  { field: "title", headerName: "タイトル", width: 200 },
  { field: "description", headerName: "内容", width: 300 },
];

interface Props {
  data: GetTaskResponse[];
}

const TaskGrid = ({ data }: Props) => {
  const rows: GridRowsProp = data.map((task) => ({
    id: task.taskId.toString(),
    taskId: task.taskId,
    title: task.title,
    description: task.description,
  }));

  return (
    <ThemeProvider theme={theme}>
      <div style={{ height: 500, width: "100%" }}>
        <DataGrid rows={rows} columns={columns} />
      </div>
    </ThemeProvider>
  );
};

export default TaskGrid;
