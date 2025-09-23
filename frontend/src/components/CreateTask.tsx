"use client";

import { TaskService } from "@/gen/task/v1/task_pb";
import { useClient } from "@/hooks/useCleint";
import { useState } from "react";

const CreateTask = () => {
  const [taskId, setTaskId] = useState<bigint>();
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
    <div className="grid gap-6 mb-6 md:grid-cols-2">
      <div>
        <label className="block mb-2 text-sm font-medium text-gray-900 dark:text-white">
          タイトル
        </label>
        <input
          type="text"
          value={title}
          onChange={(e) => setTtitle(e.target.value)}
          className="bg-bg-gray-50 border border-gray-300 text-gray-900 text-sm rounded-lg focus:ring-blue-500 focus:border-blue-500 block w-full p-2.5 dark:bg-gray-700 dark:border-gray-600 dark:placeholder-gray-400 dark:text-white dark:focus:ring-blue-500 dark:focus:border-blue-500"
        />
      </div>
      <div>
        <label className="block mb-2 text-sm font-medium text-gray-900 dark:text-white">
          内容
        </label>
        <textarea
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          className="bg-gray-50 border border-gray-300 text-gray-900 text-sm rounded-lg focus:ring-blue-500 focus:border-blue-500 block w-full p-2.5 dark:bg-gray-700 dark:border-gray-600 dark:placeholder-gray-400 dark:text-white dark:focus:ring-blue-500 dark:focus:border-blue-500"
        ></textarea>
      </div>
      <div>
        <button
          onClick={handlCreate}
          className="text-white bg-blue-700 hover:bg-blue-800 focus:ring-4 focus:outline-none focus:ring-blue-300 font-medium rounded-lg text-sm w-full sm:w-auto px-5 py-2.5 text-center dark:bg-blue-600 dark:hover:bg-blue-700 dark:focus:ring-blue-800"
        >
          登録
        </button>
      </div>
    </div>
  );
};

export default CreateTask;
