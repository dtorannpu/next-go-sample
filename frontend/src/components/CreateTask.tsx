"use client";

import { TaskService } from "@/gen/task/v1/task_pb";
import { useClient } from "@/hooks/useCleint";
import { useState } from "react";

const CreateTask = () => {
  const [taskId, setTaskId] = useState("");
  const [title, setTtitle] = useState("");
  const [description, setDescription] = useState("");
  const taskService = useClient(TaskService);

  const handlCreate = async () => {
    const response = await taskService.createTask({
      title: title,
      description: description,
    });

    setTaskId(response.taskId);
  };

  return (
    <div>
      <div>
        タイトル:
        <input
          type="text"
          value={title}
          onChange={(e) => setTtitle(e.target.value)}
        />
      </div>
      <div>
        内容:{description}{" "}
        <textarea
          value={description}
          onChange={(e) => setDescription(e.target.value)}
        ></textarea>
      </div>
      <div>
        <button onClick={handlCreate}>登録</button>
      </div>
    </div>
  );
};

export default CreateTask;
