import { useTranslation } from 'react-i18next'

const COLS = 8
const ROWS = 4
const DATA_COLS = 6

/**
 * Erasure-coding stripe: each row is one object stripe split into
 * 6 data shards (filled) + 2 parity shards (outlined). One row "loses"
 * two shards mid-animation to show the set still reads back.
 */
export function ErasureCodingGrid() {
  const { t } = useTranslation()
  const cells = []
  for (let row = 0; row < ROWS; row++) {
    for (let col = 0; col < COLS; col++) {
      const parity = col >= DATA_COLS
      const lost = row === 2 && (col === 1 || col === 4)
      const delay = row * 90 + col * 45 + (parity ? 280 : 0)
      cells.push(
        <span
          key={`${row}-${col}`}
          className={[
            'ec-cell',
            parity ? 'ec-parity' : 'ec-data',
            lost ? 'ec-lost' : '',
          ].join(' ')}
          style={{ animationDelay: `${delay}ms` }}
        />
      )
    }
  }

  return (
    <figure className="ec-figure" aria-hidden="true">
      <div className="ec-grid">{cells}</div>
      <figcaption className="ec-caption">
        <div className="ec-legends">
          <span className="ec-legend">
            <i className="ec-swatch ec-data" /> {t('login.dataShard')}
          </span>
          <span className="ec-legend">
            <i className="ec-swatch ec-parity" /> {t('login.parityShard')}
          </span>
        </div>
        <p>{t('login.ecNote')}</p>
      </figcaption>
    </figure>
  )
}
