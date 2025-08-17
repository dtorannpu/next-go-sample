"use client";

import { TaskService } from "@/gen/task/v1/task_pb";
import { useClient } from "@/hooks/useCleint";
import { useState } from "react";

const GetTask = () => {
  const [taskId, setTaskId] = useState("");
  const [title, setTtitle] = useState("");
  const [description, setDescription] = useState("");
  const taskService = useClient(TaskService);

  const handleGet = async () => {
    const response = await taskService.getTask({
      taskId: "12345",
    });

    setTaskId(response.taskId);
    setTtitle(response.title);
    setDescription(response.description);
  };

  return (
    <div>
      <div>タスクID:{taskId}</div>
      <div>タイトル:{title}</div>
      <div>内容:{description}</div>
      <div>
        <button onClick={handleGet}>取得</button>
      </div>
    </div>
  );
};

export default GetTask;
