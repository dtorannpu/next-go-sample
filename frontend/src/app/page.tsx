"use client";

import TaskGrid from "@/components/TaskGrid";
import { GetTaskResponse, TaskService } from "@/gen/task/v1/task_pb";
import { useClient } from "@/hooks/useCleint";
import { useEffect, useState } from "react";

const Page = () => {
  const [data, setData] = useState<GetTaskResponse[]>([]);
  const [loading, setLoading] = useState(true);
  const [dataLoading, setDataLoading] = useState(false);

  const taskService = useClient(TaskService);

  const hanndleDelete = async (id: bigint) => {
    if (confirm(`タスクID ${id} を削除しますか？`)) {
      setDataLoading(true);
      try {
        await taskService.deleteTask({ taskId: id });
        const response = await taskService.listTasks({});
        setData(response.tasks);
      } finally {
        setDataLoading(false);
      }
    }
  };

  useEffect(() => {
    async function fetchTasks() {
      const response = await taskService.listTasks({});
      setData(response.tasks);
      setLoading(false);
    }
    fetchTasks();
  }, []);

  if (loading) return <p>Loading...</p>;

  return (
    <div>
      <TaskGrid data={data} onDelete={hanndleDelete} loading={dataLoading} />
    </div>
  );
};

export default Page;
