import dayjs from "dayjs"
import TaskCommon from "./TaskCommon"

const toYmdLocal = (input) => {
  const date = input instanceof Date ? input : new Date(input);
  const y = date.getFullYear();
  const m = String(date.getMonth() + 1).padStart(2, "0");
  const d = String(date.getDate()).padStart(2, "0");
  return `${y}-${m}-${d}`;
};

const TaskHelper = {

  statusList: (
    taskArray, projectId, setStatTasks1, setStatTasks2, setStatTasks3 , setTasks
  ) =>{
      const out = []
      taskArray.forEach((element) => {
        let row = element;
        let complete = toYmdLocal(element.complete)
        console.log("complete=", complete)
        let start_date = toYmdLocal(element.start_date)
        console.log("start_date=", start_date)
        element.end_date = complete;
        element.start_date = start_date;
        out.push(element)
      });              
      setTasks(out)
      const ar = TaskCommon.getStatusArray(out)
      console.log(ar)
      setStatTasks1(ar.ar1)
      setStatTasks2(ar.ar2)
      setStatTasks3(ar.ar3)

  },

}
export default TaskHelper;