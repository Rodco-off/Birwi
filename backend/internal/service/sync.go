package service

import (
	"time"

	"github.com/Rodco-off/Birwi/internal/domain"
	"github.com/Rodco-off/Birwi/internal/moex"
	"github.com/Rodco-off/Birwi/internal/repository"
)

type ServiceSync struct {
	moex       *moex.Client
	secRepo    *repository.SecurityRepository
	secMetRepo *repository.SecurityMetricsRepository
	queue      *repository.QueueTaskRepository
}

func NewServiceSync(moex *moex.Client, secRepo *repository.SecurityRepository,
	secMetRepo *repository.SecurityMetricsRepository, queue *repository.QueueTaskRepository) *ServiceSync {
	return &ServiceSync{
		moex:       moex,
		secRepo:    secRepo,
		secMetRepo: secMetRepo,
		queue:      queue,
	}
}

func (s *ServiceSync) SyncSecurities() error {
	securities, err := s.moex.GetMinInfoSecurities()
	if err != nil {
		return err
	}

	for _, security := range securities {
		if !s.secRepo.CheckHaveSecurity(security.SECID) {
			engine, market, err := moex.GetEngineAndMarket(security.Group)
			if err != nil {
				return err
			}

			fullInfo, err := s.moex.GetFullInfoSecurities(engine, market, security.PrimaryBoardID, security.SECID)
			if err != nil {
				return err
			}

			newSecurity := &domain.Security{
				Ticker:       &fullInfo.SECID,
				BoardID:      &security.PrimaryBoardID,
				ISIN:         &fullInfo.ISIN,
				Name:         &fullInfo.ShortName,
				Type:         &fullInfo.Type,
				CurrencyID:   &fullInfo.Currency,
				FaceUnit:     &fullInfo.FaceUnit,
				LotSize:      &fullInfo.LotSize,
				FaceValue:    &fullInfo.FaceValue,
				MaturityDate: nil,
			}
			qouteUpdateAt, err := time.Parse("2006-01-02 15:04:0", fullInfo.QuotedUpdateAt)
			if err != nil {
				return err
			}
			newSecurityMetrics := &domain.SecurityMetrics{
				SecurityID:     newSecurity.ID,
				CurrentPrice:   &fullInfo.CurrentPrice,
				PrevPrice:      &fullInfo.PrevPrice,
				Volume:         &fullInfo.Volume,
				QuoteUpdatedAt: &qouteUpdateAt,
			}

			s.secRepo.Create(newSecurity)
			s.secMetRepo.Create(newSecurityMetrics)
		}
	}
	return nil
}
