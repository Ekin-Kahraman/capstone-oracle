import { CircuitBoard, CodeXml, Layers3 } from 'lucide-react'

function Ether() {
  return (
    <g>
      <path d="M20 2 9 20 20 15Z" fill="#d7e6ff" />
      <path d="M20 2 31 20 20 15Z" fill="#8099fb" />
      <path d="M9 20 20 15 20 26Z" fill="#a7beff" />
      <path d="M31 20 20 15 20 26Z" fill="#5069dd" />
      <path d="M9 22 20 29 20 38Z" fill="#d7e6ff" />
      <path d="M31 22 20 29 20 38Z" fill="#8099fb" />
    </g>
  )
}

export function Coin({ pair, small = false }: { pair: string; small?: boolean }) {
  const size = small ? 25 : 39
  const name = pair.slice(0, 3)
  return (
    <svg width={size} height={size} viewBox="0 0 40 40" aria-hidden="true">
      <circle
        cx="20"
        cy="20"
        r="20"
        fill={name === 'BTC' ? '#ff9416' : name === 'ETH' ? '#566de7' : '#15151e'}
      />
      {name === 'ETH' && (
        <g transform="translate(4 4) scale(.8)">
          <Ether />
        </g>
      )}
      {name === 'BTC' && (
        <text
          x="20"
          y="29"
          fontSize="25"
          fontWeight="700"
          fill="white"
          textAnchor="middle"
          transform="rotate(13 20 20)"
        >
          ₿
        </text>
      )}
      {name === 'SOL' && (
        <g>
          <path d="M12 10h20l-4 5H8Z" fill="#49efb4" />
          <path d="M8 17.5h20l4 5H12Z" fill="#55bbed" />
          <path d="M12 25h20l-4 5H8Z" fill="#b16dff" />
        </g>
      )}
    </svg>
  )
}

function Kafka() {
  return (
    <g stroke="currentColor" strokeWidth="2.8" fill="none">
      <path d="M15 7v6m0 14v6m5-16 8-5m-8 11 8 5" />
      <circle cx="15" cy="20" r="6" />
      {[
        [15, 4],
        [31, 10],
        [31, 30],
        [15, 36],
      ].map(([x, y]) => (
        <circle key={y} cx={x} cy={y} r="3.2" />
      ))}
    </g>
  )
}

const colours = ['#60c1ff', '#a58bff', '#68e2ec', '#ff776f', '#9baaff']

// The SVG describes the physical layout. Labels and live readings come from the monitor.
export function Station({ index }: { index: number }) {
  const id = 'station' + index
  return (
    <svg className="station" viewBox="0 0 150 118" aria-hidden="true" style={{ color: colours[index] }}>
      <defs>
        <linearGradient id={id + '-top'} x1="0" y1="0" x2="1" y2="1">
          <stop stopColor="currentColor" stopOpacity=".65" />
          <stop offset="1" stopColor="currentColor" stopOpacity=".12" />
        </linearGradient>
        <linearGradient id={id + '-side'}>
          <stop stopColor="currentColor" stopOpacity=".3" />
          <stop offset=".48" stopColor="currentColor" stopOpacity=".5" />
          <stop offset=".51" stopColor="currentColor" stopOpacity=".1" />
          <stop offset="1" stopColor="currentColor" stopOpacity=".33" />
        </linearGradient>
        <radialGradient id={id + '-light'}>
          <stop stopColor="currentColor" stopOpacity=".42" />
          <stop offset="1" stopColor="currentColor" stopOpacity="0" />
        </radialGradient>
      </defs>
      <ellipse cx="75" cy="88" rx="74" ry="29" fill={'url(#' + id + '-light)'} />
      <g stroke="currentColor" strokeLinejoin="round">
        <path d="M9 79 75 47 141 79 75 112Z" fill="none" opacity=".38" strokeDasharray="2 3" />
        {[0, -10, -20].map((y) => (
          <g key={y} transform={'translate(0 ' + y + ')'}>
            <path d="M26 77 75 53 124 77V85L75 109 26 85Z" fill="#0e1937" />
            <path
              d="M26 77 75 101 124 77V85L75 109 26 85Z"
              fill={'url(#' + id + '-side)'}
              strokeOpacity=".5"
            />
            <path d="M26 77 75 53 124 77 75 101Z" fill={'url(#' + id + '-top)'} strokeOpacity=".9" />
            <path d="M31 84 46 91M50 93 53 94.5" stroke="#ebf7ff" strokeWidth="1.6" />
            <path d="M111 88 118 84" strokeWidth="2" />
          </g>
        ))}
      </g>
      <g className="symbol">
        {index === 0 && (
          <g>
            <rect
              x="49"
              y="14"
              width="52"
              height="40"
              rx="8"
              fill="#1c5195"
              stroke="currentColor"
              strokeWidth="2"
            />
            <rect
              x="46"
              y="11"
              width="52"
              height="40"
              rx="7"
              fill="#153966"
              stroke="#a8e3ff"
              strokeWidth="1.6"
            />
            <CodeXml x="56" y="15" width="32" height="32" strokeWidth="2.2" color="#e6f6ff" />
          </g>
        )}
        {index === 1 && (
          <g transform="translate(46 5) scale(1.35)" color="#cebdff">
            <Kafka />
          </g>
        )}
        {index === 2 && (
          <CircuitBoard
            x="50"
            y="8"
            width="50"
            height="50"
            fill="#184b5b"
            strokeWidth="1.65"
            color="#9dffff"
          />
        )}
        {index === 3 && (
          <Layers3
            x="45"
            y="2"
            width="60"
            height="60"
            fill="#e44d51"
            strokeWidth="1.5"
            color="#ffaca8"
          />
        )}
        {index === 4 && (
          <g transform="translate(40 -5) scale(1.75)">
            <Ether />
          </g>
        )}
      </g>
    </svg>
  )
}
