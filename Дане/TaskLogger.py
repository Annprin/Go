from collections import defaultdict


class TaskLogger:

    tasks = defaultdict(list)
    tasks_done = []

    def add_task(self, task_name, priority):
        self.tasks[priority].append(task_name)

    def complete_the_highest_priority_task(self):
        key_max = max((key for key, value in self.tasks.items() if value), default=None)
        if key_max:
            task = self.tasks[key_max].pop(0)
            self.tasks_done.append(task)

    def get_pending_tasks(self):
        res = []
        for key in sorted(self.tasks.keys(), reverse=True):
            res += self.tasks[key]
        return res
    
    def get_completed_tasks(self):
        return self.tasks_done