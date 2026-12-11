import ItemPopularCompanies from './ItemPopularCompanies/ItemPopularCompanies';

function PopularCompanies({ className = '', companies = [] }) {
  return (
    <div className={`popular-companies-${className}`}>
      <h2>Популярные компании</h2>
      <ul>
        {companies.map((company) => (
          <li key={company.id}>
            <ItemPopularCompanies
              nameComapny={company.name}
              description={company.description}
              companyUP={company.companyUP}
            />
          </li>
        ))}
      </ul>
    </div>
  );
}

export default PopularCompanies;