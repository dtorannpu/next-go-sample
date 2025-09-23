"use client";

import { TaskService } from "@/gen/task/v1/task_pb";
import { useClient } from "@/hooks/useCleint";
import { useState } from "react";

const GetTask = () => {
  const [taskId, setTaskId] = useState<bigint>();
  const [title, setTtitle] = useState("");
  const [description, setDescription] = useState("");
  const taskService = useClient(TaskService);

  const handleGet = async () => {
    const response = await taskService.getTask({
      taskId: BigInt(12345),
    });

    setTaskId(response.taskId);
    setTtitle(response.title);
    setDescription(response.description);
  };

  return (
    <div>
      <div>
        <label className="block mb-2 text-sm font-medium text-gray-900 dark:text-white">
          タスクID
        </label>
        {taskId}
      </div>
      <div>
        <label className="block mb-2 text-sm font-medium text-gray-900 dark:text-white">
          タイトル
        </label>
        {title}
      </div>
      <div>
        <label className="block mb-2 text-sm font-medium text-gray-900 dark:text-white">
          内容
        </label>
        {description}
      </div>
      <div>
        <button
          onClick={handleGet}
          className="text-white bg-blue-700 hover:bg-blue-800 focus:ring-4 focus:outline-none focus:ring-blue-300 font-medium rounded-lg text-sm w-full sm:w-auto px-5 py-2.5 text-center dark:bg-blue-600 dark:hover:bg-blue-700 dark:focus:ring-blue-800"
        >
          取得
        </button>
      </div>
    </div>
  );
};

export default GetTask;
