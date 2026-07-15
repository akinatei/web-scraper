document.addEventListener('DOMContentLoaded', function() {
    const form = document.getElementById('scrape-form');
    const urlsInput = document.getElementById('urls');
    const scrapeBtn = document.getElementById('scrape-btn');
    const progressDiv = document.getElementById('progress');
    const resultDiv = document.getElementById('result');
    const errorDiv = document.getElementById('error');

    form.addEventListener('submit', async function(e) {
        e.preventDefault();

        // Reset UI
        resultDiv.style.display = 'none';
        errorDiv.style.display = 'none';
        progressDiv.style.display = 'block';
        scrapeBtn.disabled = true;

        // Get URLs
        const urlsText = urlsInput.value.trim();
        const urls = urlsText.split('\n')
            .map(url => url.trim())
            .filter(url => url !== '');

        if (urls.length === 0) {
            showError('Please enter at least one URL');
            scrapeBtn.disabled = false;
            progressDiv.style.display = 'none';
            return;
        }

        try {
            const response = await fetch('/api/scrape', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ urls }),
            });

            const data = await response.json();

            if (!response.ok) {
                throw new Error(data.error || 'Scraping failed');
            }

            // Show results
            displayResults(data.response);

        } catch (error) {
            showError(error.message);
        } finally {
            progressDiv.style.display = 'none';
            scrapeBtn.disabled = false;
        }
    });

    function displayResults(data) {
        const { total, success, failed, results, errors } = data;

        let html = `
            <h3>✅ Scraping Complete!</h3>
            <ul>
                <li>Total URLs: ${total}</li>
                <li>✅ Success: ${success}</li>
                <li>❌ Failed: ${failed}</li>
            </ul>
            <h4 style="margin-top: 1rem;">Results:</h4>
            <ul>
        `;

        results.forEach(result => {
            if (result.error) {
                html += `<li style="color: #e53e3e;">❌ ${result.URL}: ${result.error}</li>`;
            } else {
                html += `
                    <li style="color: #22543d;">
                        ✅ ${result.URL} -
                        <strong>${result.Title || 'No title'}</strong>
                        (${result.WordCount || 0} words, ${result.ResponseTime/1000000}ms)
                    </li>
                `;
            }
        });

        html += '</ul>';

        // Add view results button
        html += `
            <div style="margin-top: 1rem;">
                <a href="/results" class="view-results-btn">📊 View All Results</a>
            </div>
        `;

        resultDiv.innerHTML = html;
        resultDiv.style.display = 'block';
    }

    function showError(message) {
        errorDiv.innerHTML = `❌ ${message}`;
        errorDiv.style.display = 'block';
    }
});

// Helper: View results button styling
document.addEventListener('DOMContentLoaded', function() {
    const style = document.createElement('style');
    style.textContent = `
        .view-results-btn {
            display: inline-block;
            padding: 0.75rem 1.5rem;
            background: #667eea;
            color: white;
            text-decoration: none;
            border-radius: 8px;
            font-weight: 600;
            transition: background 0.3s;
        }
        .view-results-btn:hover {
            background: #5a67d8;
        }
    `;
    document.head.appendChild(style);
});
