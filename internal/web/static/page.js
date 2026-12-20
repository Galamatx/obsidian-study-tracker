// Цвета живут в style.css, чтобы светлая и тёмная тема менялись в одном месте.
const css = (name) => getComputedStyle(document.documentElement).getPropertyValue(name).trim();

function formatMinutes(total) {
  const h = Math.floor(total / 60);
  const m = total % 60;
  return [h && `${h} ч`, m && `${m} мин`].filter(Boolean).join(" ") || "0 мин";
}

let chart;

function draw() {
  chart?.destroy();
  Chart.defaults.font.family = css("--font");
  Chart.defaults.color = css("--text-secondary");

  chart = new Chart(document.getElementById("week"), {
    type: "bar",
    data: {
      labels: weekData.labels,
      datasets: weekData.series.map((s, i) => ({
        label: s.name,
        data: s.minutes.map((m) => m / 60),
        backgroundColor: css(s.other ? "--series-other" : `--series-${i + 1}`),
        // рамка цвета фона — это просто зазор между кусочками столбика
        borderColor: css("--surface"),
        borderWidth: { top: 2 },
        borderRadius: 4,
        maxBarThickness: 24,
      })),
    },
    options: {
      maintainAspectRatio: false,
      interaction: { mode: "index", intersect: false },
      scales: {
        x: { stacked: true, grid: { display: false } },
        y: {
          stacked: true,
          border: { display: false },
          grid: { color: css("--grid") },
          ticks: { maxTicksLimit: 6, callback: (v) => `${v} ч` },
        },
      },
      plugins: {
        legend: {
          display: weekData.series.length > 1,
          position: "bottom",
          labels: { boxWidth: 12, boxHeight: 12 },
        },
        tooltip: {
          filter: (item) => item.raw > 0,
          callbacks: {
            label: (item) =>
              ` ${item.dataset.label}: ${formatMinutes(weekData.series[item.datasetIndex].minutes[item.dataIndex])}`,
          },
        },
      },
    },
  });
}

draw();
// сменили тему в системе — перекрашиваем
matchMedia("(prefers-color-scheme: dark)").addEventListener("change", draw);
