// Shared Sport and Year selectors for all Talus pages.
// Provides a single source of truth for options, defaults ("All Running" and "2026"),
// rendering, and year-list population across Volume, Activities, Run Fitness, HR Zones, and Route Builder.
(function (global) {
    const DEFAULT_SPORT = 'run';
    const DEFAULT_YEAR = '2026';

    const SPORT_OPTIONS = [
        { value: 'run', label: 'All Running' },
        { value: 'trail', label: 'Trail Running' },
        { value: 'road', label: 'Road Running' },
        { value: 'treadmill', label: 'Treadmill Running' },
        { value: 'cardio', label: 'All Cardio' },
        { value: 'hike', label: 'Hiking & Walking' },
        { value: 'ride', label: 'All Cycling' },
        { value: 'gravel', label: 'Gravel Cycling' },
        { value: 'mtb', label: 'Mountain Biking' },
        { value: 'virtual_ride', label: 'Virtual Cycling' },
        { value: 'ski_tour', label: 'Backcountry Skiing' },
        { value: 'all', label: 'All Sports' }
    ];

    let activeSportId = 'sportSelect';
    let activeYearId = 'yearSelect';
    let cachedYears = null;

    function getSportEl() {
        return document.getElementById(activeSportId);
    }

    function getYearEl() {
        return document.getElementById(activeYearId);
    }

    function getSport() {
        const el = getSportEl();
        return el ? el.value : DEFAULT_SPORT;
    }

    function getYear() {
        const el = getYearEl();
        return el ? el.value : DEFAULT_YEAR;
    }

    function getYearInt() {
        const parsed = parseInt(getYear(), 10);
        return isNaN(parsed) ? 0 : parsed;
    }

    function getSportLabel(value) {
        const v = value !== undefined ? value : getSport();
        const found = SPORT_OPTIONS.find(opt => opt.value === v);
        return found ? found.label : v;
    }

    function getValues() {
        return {
            sport: getSport(),
            year: getYear(),
            yearInt: getYearInt()
        };
    }

    function buildYearOptions(selectEl, years, selectedValue) {
        if (!selectEl) return;
        const defaultYrNum = parseInt(DEFAULT_YEAR, 10);
        const selectedStr = selectedValue !== undefined && selectedValue !== null
            ? String(selectedValue)
            : (selectEl.value || DEFAULT_YEAR);
        const selectedNum = parseInt(selectedStr, 10);

        const yearSet = new Set();
        if (!isNaN(defaultYrNum) && defaultYrNum > 0) {
            yearSet.add(defaultYrNum);
        }
        if (!isNaN(selectedNum) && selectedNum > 0) {
            yearSet.add(selectedNum);
        }
        if (Array.isArray(years)) {
            for (const y of years) {
                const n = parseInt(y, 10);
                if (!isNaN(n) && n > 1970) {
                    yearSet.add(n);
                }
            }
        }

        const sortedYears = Array.from(yearSet).sort((a, b) => b - a);
        selectEl.innerHTML = '';

        const allOpt = document.createElement('option');
        allOpt.value = '0';
        allOpt.textContent = 'All Years';
        selectEl.appendChild(allOpt);

        for (const y of sortedYears) {
            const opt = document.createElement('option');
            opt.value = String(y);
            opt.textContent = String(y);
            selectEl.appendChild(opt);
        }

        selectEl.value = selectedStr;
        if (selectEl.value !== selectedStr) {
            selectEl.value = DEFAULT_YEAR;
        }
    }

    function setYears(years) {
        if (!Array.isArray(years)) return;
        cachedYears = years.slice();
        const yearEl = getYearEl();
        if (yearEl) {
            buildYearOptions(yearEl, cachedYears, yearEl.value || DEFAULT_YEAR);
        }
    }

    async function loadYears() {
        try {
            const res = await fetch('/api/years');
            if (!res.ok) return;
            const data = await res.json();
            if (data && Array.isArray(data.years)) {
                setYears(data.years);
            }
        } catch (e) {
            console.error('Failed to load available years:', e);
        }
    }

    function init(containerOrId, options) {
        const opts = options || {};
        const container = typeof containerOrId === 'string'
            ? document.getElementById(containerOrId)
            : (containerOrId || document.getElementById('talusSelectors'));
        if (!container) return null;

        activeSportId = opts.sportId || 'sportSelect';
        activeYearId = opts.yearId || 'yearSelect';
        const defaultSport = opts.defaultSport || DEFAULT_SPORT;
        const defaultYear = opts.defaultYear !== undefined ? String(opts.defaultYear) : DEFAULT_YEAR;

        const wrapper = document.createElement('div');
        wrapper.className = 'talus-selectors';

        // Sport selector
        const sportItem = document.createElement('label');
        sportItem.className = 'talus-selector-item';
        sportItem.htmlFor = activeSportId;

        const sportLabel = document.createElement('span');
        sportLabel.className = 'talus-selector-label';
        sportLabel.textContent = 'Sport:';

        const sportSelect = document.createElement('select');
        sportSelect.id = activeSportId;
        sportSelect.className = 'talus-select talus-select-sport';
        sportSelect.setAttribute('aria-label', 'Sport filter');

        for (const opt of SPORT_OPTIONS) {
            const o = document.createElement('option');
            o.value = opt.value;
            o.textContent = opt.label;
            if (opt.value === defaultSport) {
                o.selected = true;
            }
            sportSelect.appendChild(o);
        }
        sportSelect.value = defaultSport;

        sportItem.appendChild(sportLabel);
        sportItem.appendChild(sportSelect);

        // Year selector
        const yearItem = document.createElement('label');
        yearItem.className = 'talus-selector-item';
        yearItem.htmlFor = activeYearId;

        const yearLabel = document.createElement('span');
        yearLabel.className = 'talus-selector-label';
        yearLabel.textContent = 'Year:';

        const yearSelect = document.createElement('select');
        yearSelect.id = activeYearId;
        yearSelect.className = 'talus-select talus-select-year';
        yearSelect.setAttribute('aria-label', 'Year filter');
        buildYearOptions(yearSelect, cachedYears || [], defaultYear);

        yearItem.appendChild(yearLabel);
        yearItem.appendChild(yearSelect);

        wrapper.appendChild(sportItem);
        wrapper.appendChild(yearItem);

        container.innerHTML = '';
        container.appendChild(wrapper);

        sportSelect.addEventListener('change', () => {
            const state = getValues();
            if (typeof opts.onSportChange === 'function') {
                opts.onSportChange(state.sport, state);
            }
            if (typeof opts.onChange === 'function') {
                opts.onChange(state, 'sport');
            }
        });

        yearSelect.addEventListener('change', () => {
            const state = getValues();
            if (typeof opts.onYearChange === 'function') {
                opts.onYearChange(state.year, state);
            }
            if (typeof opts.onChange === 'function') {
                opts.onChange(state, 'year');
            }
        });

        if (opts.autoLoadYears !== false) {
            loadYears();
        }

        return {
            sportSelect,
            yearSelect,
            getSport,
            getYear,
            getYearInt,
            getValues,
            setYears
        };
    }

    global.TalusSelectors = {
        DEFAULT_SPORT,
        DEFAULT_YEAR,
        SPORT_OPTIONS,
        init,
        setYears,
        loadYears,
        getSport,
        getSportLabel,
        getYear,
        getYearInt,
        getValues
    };
})(window);
