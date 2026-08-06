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
    const [sortBy, setSortBy] = useState('');
    const updateName = (e) => setName(e.target.value);

    // Filtering and sorting happen in the backend; the frontend only
    // passes the selected options along.
    useEffect(() => {
        GetTasks({status: filterStatus, due: filterDate, sort: sortBy})
            .then(setTasks)
            .catch(err => setErrorMessage(String(err)));
    }, [refresh, filterStatus, filterDate, sortBy]);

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
                    <div className='shown__button' onClick={() => setSortBy('date')}>
                        Sort by added date
                    </div>
                    <div className='shown__button' onClick={() => setSortBy('priority')}>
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
