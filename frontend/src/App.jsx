import {useState, useEffect} from 'react';
import Select from 'react-select';
import './App.css';
import {GetTasks, AddTask, DeleteTask, ToggleTask} from "../wailsjs/go/main/App";

function App() {
    const priorities = [
        {value: '', label: ''},
        {value: 'low', label: 'Low'},
        {value: 'medium', label: 'Medium'},
        {value: 'high', label: 'High'}
    ];
    const statuses = [
        {value: '', label: 'All'},
        {value: 'todo', label: 'Active'},
        {value: 'done', label: 'Complete'}
    ];
    const dates = [
        {value: '', label: 'All'},
        {value: 'day', label: 'For today'},
        {value: 'week', label: 'For this week'},
        {value: 'past', label: 'Overdue'}
    ];
    const today = new Date().toISOString().split('T')[0];

    const [refresh, setRefresh] = useState(false);
    const [tasks, setTasks] = useState([]);
    const [name, setName] = useState('');
    const [priority, setPriority] = useState(priorities[0]);
    const [errorMessage, setErrorMessage] = useState('');
    const [deadline, setDeadline] = useState(today);
    const [idToRemove, setIdToRemove] = useState(0);
    const [filterStatus, setFilterStatus] = useState('');
    const [filterDate, setFilterDate] = useState('');
    const [curTasks, setCurTasks] = useState([]);
    const updateName = (e) => setName(e.target.value);

    useEffect(() => {
        GetTasks().then(setTasks);
    }, [refresh]);

    useEffect(() => {
        GetTasks().then(setCurTasks);
        const now = new Date();
        const todayStart = new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime();

        if (filterDate === '') {
            setTasks(curTasks);
        } else if (filterDate === 'day') {
            const todayEnd = todayStart + 24 * 60 * 60 * 1000 - 1;
            setTasks(curTasks.filter(x => x.deadline >= todayStart && x.deadline <= todayEnd));
        } else if (filterDate === 'week') {
            const weekStart = new Date(now.getFullYear(), now.getMonth(), now.getDate() - ((now.getDay() + 6) % 7)).getTime();
            const weekEnd = weekStart + 7 * 24 * 60 * 60 * 1000 - 1;
            setTasks(curTasks.filter(x => x.deadline >= todayStart && x.deadline <= weekEnd));
        } else if (filterDate === 'past') {
            setTasks(curTasks.filter(x => x.deadline < todayStart));
        }
    }, [filterDate]);

    function add() {
        if (name === '') {
            setErrorMessage('Please enter a valid name');
            return;
        }
        AddTask(name, priority.value, new Date(deadline).getTime())
            .then(() => {
                setRefresh(r => !r);
                setName('');
                setErrorMessage('');
            })
            .catch(err => setErrorMessage(String(err)));
    }

    function toggle(id) {
        ToggleTask(id)
            .then(() => setRefresh(r => !r))
            .catch(err => setErrorMessage(String(err)));
    }

    function remove(id) {
        setIdToRemove(id);
    }

    function cancelDelete() {
        setIdToRemove(0);
    }

    function confirmDelete() {
        DeleteTask(idToRemove)
            .then(() => setRefresh(r => !r))
            .catch(err => setErrorMessage(String(err)));
        setIdToRemove(0);
    }

    function sortByDate() {
        let temp = [...tasks];
        temp.sort((a, b) => a.id - b.id);
        setTasks(temp);
    }

    function sortByPriority() {
        let temp = [...tasks];
        temp.sort((a, b) => {
            let x = 0, y = 0;

            if (a.priority === '') x = 0;
            else if (a.priority === 'low') x = 1;
            else if (a.priority === 'medium') x = 2;
            else if (a.priority === 'high') x = 3;

            if (b.priority === '') y = 0;
            else if (b.priority === 'low') y = 1;
            else if (b.priority === 'medium') y = 2;
            else if (b.priority === 'high') y = 3;

            return x - y;
        });
        setTasks(temp);
    }

    return (
        <div id="App">
            <div id="main" classNames={idToRemove > 0 ? 'waiting' : ''}>
                <h1>To-do List</h1>
                <div id="error">
                    {errorMessage}
                </div>
                <div id="input" className="input-box">
                    <input id="name" className="input" onChange={updateName} value={name} placeholder='Task title' autoComplete="off" name="input" type="text"/>
                    <Select
                        options={priorities}
                        onChange={setPriority}
                        value={priority}
                        defaultValue={priorities[0]}
                    />
                    <input type="date" defaultValue={today} min={today} onChange={(e) => setDeadline(e.target.value)}/>
                    <button className="btn" onClick={add}>Add</button>
                </div>

                <div id='filter'>
                    <Select
                        options={statuses}
                        onChange={e => setFilterStatus(e.value)}
                        placeholder='Filter by status'
                    />
                    <Select
                        options={dates}
                        onChange={e => setFilterDate(e.value)}
                        placeholder='Filter by deadline'
                    />
                    <div className='shown__button' onClick={sortByDate}>
                        Sort by added date
                    </div>
                    <div className='shown__button' onClick={sortByPriority}>
                        Sort by priority
                    </div>
                </div>
                
                <div id='tables'>
                    <table className={filterStatus.length == 0 || filterStatus === 'done' ? '' : 'hidden'}>
                        <caption>Completed tasks</caption>
                        <tbody>
                            {tasks
                            .filter(t => t.status === 'done')
                            .map(t => (
                                <tr key={t.id}>
                                    <td className='strike' onClick={() => toggle(t.id)}>{t.title}</td>
                                    <td>{t.priority.charAt(0).toUpperCase() + t.priority.slice(1)}</td>
                                    <td className='delete' onClick={() => remove(t.id)}>Delete</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>


                    <table className={filterStatus.length == 0 || filterStatus === 'todo' ? '' : 'hidden'}>
                        <caption>Active tasks</caption>
                        <tbody>
                            {tasks
                            .filter(t => t.status === 'todo')
                            .map(t => (
                                <tr key={t.id}>
                                    <td onClick={() => toggle(t.id)}>{t.title}</td>
                                    <td>{t.priority.charAt(0).toUpperCase() + t.priority.slice(1)}</td>
                                    <td>{new Date(t.deadline).toISOString().split('T')[0]}</td>
                                    <td className='delete' onClick={() => remove(t.id)}>Delete</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            </div>

            <div className={idToRemove > 0 ? 'shown' : 'hidden'}>
                <div className='shown__cont'>
                    <div>Are you sure to delete the task</div>
                    <div className='shown__buttons'>
                        <div onClick={cancelDelete}>No, cancel</div>
                        <div onClick={confirmDelete}>Yes, delete</div>
                    </div>
                </div>
            </div>
        </div>
    )
}

export default App
