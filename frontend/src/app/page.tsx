"use client";

import TaskGrid from "@/components/TaskGrid";
import { GetTaskResponse, TaskService } from "@/gen/task/v1/task_pb";
import { useClient } from "@/hooks/useCleint";
import { useEffect, useState } from "react";

const Page = () => {
  const [data, setData] = useState<GetTaskResponse[]>([]);
  const [loadingg, setLoading] = useState(true);

  const taskService = useClient(TaskService);

  useEffect(() => {
    async function fetchTasks() {
      const response = await taskService.listTasks({});
      setData(response.tasks);
      setLoading(false);
    }
    fetchTasks();
  }, []);

  if (loadingg) return <p>Loading...</p>;

  return (
    <div>
      <TaskGrid data={data} />
    </div>
  );
};

export default Page;
