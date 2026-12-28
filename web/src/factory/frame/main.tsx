/* The entry of the sandboxed bundle. */
import { connect } from './bridge';
import './frame.css';

connect(document.getElementById('root')!);
