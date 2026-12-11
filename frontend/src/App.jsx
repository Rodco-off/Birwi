import TextAreaSearchCompany from './components/SearchTextArea/SearchTextArea.jsx'
import PopularCompanies from './components/PopularCompanies/PopularCompanies.jsx'


function App() {
	return (
		<div className="App">
		<h1>Поиск компании по ИНН или названию</h1>
			<TextAreaSearchCompany className="search" placeholder="Введите ИНН или название компании" />
			<PopularCompanies className="list" companies={companies} />
		</div>
	);
}

export default App;