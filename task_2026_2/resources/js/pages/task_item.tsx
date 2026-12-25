import React, { useState , useEffect } from 'react';
import { 
  PlusCircle, CheckSquare,
  Plus, Check, Trash2, Calendar , 
  Edit2, ExternalLink, X, Bookmark as BookmarkIcon, Search
} from 'lucide-react';
import Config from '../config'
import Head from "../components/Head";
import { TaskDialog } from '../components/task_item/TaskDialog';
import { TaskCard } from '../components/task_item/TaskCard';
import { AnimatePresence, motion } from 'motion/react';
import Container from '../components/Container'
import TaskHelper from "../components/task_item/TaskHelper"
import LibAuth from "../lib/LibAuth"

let projectId = 0;

export default function Page() {
  const [tasks, setTasks] = useState<[]>([]);
  const [statTasks1, setStatTasks1] = useState<[]>([]);
  const [statTasks2, setStatTasks2] = useState<[]>([]);
  const [statTasks3, setStatTasks3] = useState<[]>([]);

  const [isDialogOpen, setIsDialogOpen] = useState(false);
  const [editingTask, setEditingTask] = useState<Task | null>(null);

  useEffect(() => {
    LibAuth.isValidLogin();
  }, []);
    
  const getTaskList = async() => {
    try{
        const send = {project_id: projectId}
        const response = await fetch('/api/task_item_list', {
          method: 'POST', // リクエストメソッドを指定
          headers: {
            'Content-Type': 'application/json' // JSONを送ることを伝える
          },
          body: JSON.stringify(send) // データをJSON文字列に変換
        });
        // レスポンスのステータスコードを確認
        if (!response.ok) {
          throw new Error(`HTTPエラー! ステータス: ${response.status}`);
        }
        const result = await response.json();
        console.log('成功:', result);
        if(!result.data){
          return;
        }
        const json2 = JSON.parse(result.data)
        console.log("#json2");
        console.log(json2);
        if(!json2.data){
          return;
        }
        if(json2.ret === 1){
          const json3 = JSON.parse(json2.data)
          console.log("#json3");
          console.log(json3.rows);
          //return;
          TaskHelper.statusList(
            json3.rows, projectId, setStatTasks1, setStatTasks2, setStatTasks3, setTasks
          );
        }        
    }catch(e){ console.log(e) }
  }
  useEffect(() => {
    (async () => {
      const searchParams = new URLSearchParams(window.location.search);
      const id_str = searchParams.get('project_id') || "";
      projectId = Number(id_str);
      console.log("project_id=", projectId )
      getTaskList();
    })()
  }, []);  
  const handleOpenNew = () => {
    setEditingTask(null);
    setIsDialogOpen(true);
  };

  const handleOpenEdit = (task: Task) => {
    setEditingTask(task);
    setIsDialogOpen(true);
  };

  const handleSave = async(taskData: Omit<Task, 'id' | 'createdAt'>) => {
    taskData.project_id = projectId;
    taskData.user_id = 0;
    const end_date = new Date(`${taskData.end_date}T00:00:00+09:00`).getTime();
    const start_date = new Date(`${taskData.start_date}T00:00:00+09:00`).getTime();
    taskData.complete = end_date;
    taskData.start_date = start_date;
    console.log(" taskData.complete=", end_date)

    if (editingTask) {
      console.log("#update-start")
      console.log(taskData)
      try{
        taskData.id = editingTask.id;
        const response = await fetch('/api/task_item_update', {
          method: 'POST', // リクエストメソッドを指定
          headers: {
            'Content-Type': 'application/json' // JSONを送ることを伝える
          },
          body: JSON.stringify(taskData) // データをJSON文字列に変換
        });
        if (!response.ok) {
          throw new Error(`HTTPエラー! ステータス: ${response.status}`);
        }
        // 返ってきたJSONデータを解析
        const result = await response.json();
        console.log('成功:', result);        
        getTaskList();
      }catch(e){ console.log(e) }
    } else {
      console.log(taskData)
      try{
        const response = await fetch('/api/task_item_add', {
          method: 'POST', // リクエストメソッドを指定
          headers: {
            'Content-Type': 'application/json' // JSONを送ることを伝える
          },
          body: JSON.stringify(taskData) // データをJSON文字列に変換
        });
        // レスポンスのステータスコードを確認
        if (!response.ok) {
          throw new Error(`HTTPエラー! ステータス: ${response.status}`);
        }

        // 返ってきたJSONデータを解析
        const result = await response.json();
        console.log('成功:', result);        
        getTaskList();
      }catch(e){ console.log(e) }
    }
  };  

  const handleDelete = async(id: string) => {
    if (window.confirm('Are you sure you want to delete this task?')) {
      const deleteDat = {id: Number(id)}
      try{
        const response = await fetch('/api/task_item_delete', {
          method: 'POST', // リクエストメソッドを指定
          headers: {
            'Content-Type': 'application/json' // JSONを送ることを伝える
          },
          body: JSON.stringify(deleteDat) // データをJSON文字列に変換
        });
        // レスポンスのステータスコードを確認
        if (!response.ok) {
          throw new Error(`HTTPエラー! ステータス: ${response.status}`);
        }
        // 返ってきたJSONデータを解析
        const result = await response.json();
        console.log('成功:', result);        
        getTaskList();      
      }catch(e){ console.log(e) }
    }
  };


  return(
  <Container>  
    <div className="w-full min-h-screen bg-gray-50 font-sans">      
      <div className="w-full bg-white border-b border-gray-200">
        <div className="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 h-16 flex items-center justify-between">
          <div className="flex items-center gap-2 text-gray-900">
            <CheckSquare className="text-blue-600" size={24} />
            <h1 className="text-xl font-bold tracking-tight">Tasks</h1>
          </div>
          <button
            onClick={handleOpenNew}
            className="inline-flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white text-sm font-medium rounded-lg transition-colors shadow-sm"
          >
            <PlusCircle size={18} />
            <span className="hidden sm:inline">New Task</span>
          </button>
        </div>        
      </div>  

      {/* main */}
      <main className="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        {tasks.length === 0 ? (
          <motion.div 
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
            className="flex flex-col items-center justify-center text-center py-20 bg-white border border-gray-200 border-dashed rounded-2xl"
          >
            <div className="w-16 h-16 bg-blue-50 text-blue-500 rounded-full flex items-center justify-center mb-4">
              <CheckSquare size={32} />
            </div>
            <h2 className="text-lg font-medium text-gray-900 mb-1">No tasks yet</h2>
            <p className="text-gray-500 mb-6 max-w-sm">
              Get started by creating your first task to keep track of your work and projects.
            </p>
            <button
              onClick={handleOpenNew}
              className="inline-flex items-center gap-2 px-5 py-2.5 bg-white border border-gray-300 hover:bg-gray-50 text-gray-700 text-sm font-medium rounded-lg transition-colors shadow-sm"
            >
              <PlusCircle size={18} />
              Create Task
            </button>
          </motion.div>
        ) : (
          <div className="flex flex-row">
            {/* status-col */}
            <div className="flex-1 text-center p-2 m-1">
              <div className="text-lg font-bold text-blue-600">None</div>
              {statTasks1.map((task) => (
                <TaskCard
                  key={task.id}
                  task={task}
                  onEdit={handleOpenEdit}
                  onDelete={handleDelete}
                />
              ))}              
            </div>
            <div className="flex-1 text-center p-2 m-1">
              <div className="text-lg font-bold text-blue-600">Working</div>
              {statTasks2.map((task) => (
                <TaskCard
                  key={task.id}
                  task={task}
                  onEdit={handleOpenEdit}
                  onDelete={handleDelete}
                />
              ))}              
            </div>
            <div className="flex-1 text-center p-2 m-1">
              <div className="text-lg font-bold text-blue-600">Complete</div>
              {statTasks3.map((task) => (
                <TaskCard
                  key={task.id}
                  task={task}
                  onEdit={handleOpenEdit}
                  onDelete={handleDelete}
                />
              ))}              
            </div>
          </div>     
        )}
      </main>

      {/* Task Dialog Portal */}
      <TaskDialog
        isOpen={isDialogOpen}
        onClose={() => setIsDialogOpen(false)}
        onSave={handleSave}
        initialData={editingTask}
      />
    </div>
  </Container>
  );  
}

