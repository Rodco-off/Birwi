function ItemPopularCompanies({
    className = '',
    nameComapny,
    description,
    companyUP
}) {
    return (
        <div className={`item-popular-companies-${className}`}>
            <h2>{nameComapny}</h2>
            <p>{description}</p>
            <p>Рост компании за год: {companyUP}</p>
        </div>
    )
}

export default ItemPopularCompanies