import './StyleSearchTextArea.css';

function SearchTextArea({
  className='',
  placeholder,
}) {
  return (
    <div className={`textarea-${className}`}>
      <textarea className="textarea" placeholder={placeholder}></textarea>
    </div>
  );
}

export default SearchTextArea;