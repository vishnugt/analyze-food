// DOM Elements
const uploadArea = document.getElementById('uploadArea');
const urlInputArea = document.getElementById('urlInputArea');
const fileInput = document.getElementById('fileInput');
const urlInput = document.getElementById('urlInput');
const browseBtn = document.getElementById('browseBtn');
const loadUrlBtn = document.getElementById('loadUrlBtn');
const fileModeBtn = document.getElementById('fileModeBtn');
const urlModeBtn = document.getElementById('urlModeBtn');
const previewSection = document.getElementById('previewSection');
const imagePreview = document.getElementById('imagePreview');
const analyzeBtn = document.getElementById('analyzeBtn');
const clearBtn = document.getElementById('clearBtn');
const loadingSection = document.getElementById('loadingSection');
const resultsSection = document.getElementById('resultsSection');
const errorSection = document.getElementById('errorSection');
const errorMessage = document.getElementById('errorMessage');
const retryBtn = document.getElementById('retryBtn');
const newAnalysisBtn = document.getElementById('newAnalysisBtn');

// State
let selectedFile = null;
let imageDataURL = null; // Store the image data URL for display
let imageURL = null; // Store the image URL for URL mode
let inputMode = 'file'; // 'file' or 'url'

// API Configuration
const API_BASE_URL = window.location.origin;

// Event Listeners
browseBtn.addEventListener('click', () => fileInput.click());
fileInput.addEventListener('change', handleFileSelect);
loadUrlBtn.addEventListener('click', handleUrlLoad);
fileModeBtn.addEventListener('click', () => switchMode('file'));
urlModeBtn.addEventListener('click', () => switchMode('url'));
analyzeBtn.addEventListener('click', analyzeImage);
clearBtn.addEventListener('click', resetUpload);
retryBtn.addEventListener('click', resetUpload);
newAnalysisBtn.addEventListener('click', resetUpload);

// URL input - press Enter to load
urlInput.addEventListener('keypress', (e) => {
    if (e.key === 'Enter') {
        handleUrlLoad();
    }
});

// Drag and Drop
uploadArea.addEventListener('dragover', (e) => {
    e.preventDefault();
    uploadArea.classList.add('drag-over');
});

uploadArea.addEventListener('dragleave', () => {
    uploadArea.classList.remove('drag-over');
});

uploadArea.addEventListener('drop', (e) => {
    e.preventDefault();
    uploadArea.classList.remove('drag-over');

    const files = e.dataTransfer.files;
    if (files.length > 0) {
        handleFile(files[0]);
    }
});

uploadArea.addEventListener('click', (e) => {
    // Only trigger if clicking the upload area itself, not the button
    if (e.target === uploadArea || e.target.classList.contains('upload-icon') ||
        e.target.classList.contains('upload-text') || e.target.classList.contains('upload-hint')) {
        fileInput.click();
    }
});

// Mode Switcher
function switchMode(mode) {
    inputMode = mode;

    // Update button states
    if (mode === 'file') {
        fileModeBtn.classList.add('active');
        urlModeBtn.classList.remove('active');
        uploadArea.style.display = 'block';
        urlInputArea.style.display = 'none';
    } else {
        urlModeBtn.classList.add('active');
        fileModeBtn.classList.remove('active');
        uploadArea.style.display = 'none';
        urlInputArea.style.display = 'block';
    }

    // Reset state when switching modes
    selectedFile = null;
    imageDataURL = null;
    imageURL = null;
}

// File Selection Handler
function handleFileSelect(e) {
    const file = e.target.files[0];
    if (file) {
        handleFile(file);
    }
}

// URL Load Handler
function handleUrlLoad() {
    const url = urlInput.value.trim();

    // Basic URL validation
    if (!url) {
        showError('Please enter an image URL');
        return;
    }

    try {
        const urlObj = new URL(url);
        if (!urlObj.protocol.match(/^https?:$/)) {
            showError('URL must start with http:// or https://');
            return;
        }
    } catch (e) {
        showError('Invalid URL format');
        return;
    }

    // Store the URL
    imageURL = url;
    selectedFile = null;

    // Show preview with the URL
    imagePreview.style.display = 'block';
    imagePreview.src = url;
    imageDataURL = url; // For displaying in results

    // Add error handler for image load failure
    imagePreview.onerror = function() {
        showError('Failed to load image from URL. Please check the URL and try again.');
        imagePreview.style.display = 'none';
    };

    imagePreview.onload = function() {
        showSection('preview');
    };
}

// File Validation and Preview
function handleFile(file) {
    // Validate file type
    const validTypes = ['image/jpeg', 'image/jpg', 'image/png', 'image/heic', 'image/heif', 'image/webp', 'image/gif', 'image/bmp'];
    if (!validTypes.includes(file.type)) {
        showError('Invalid file type. Supported formats: JPEG, PNG, WebP, GIF, BMP, HEIC');
        return;
    }

    // Validate file size (5MB)
    if (file.size > 5 * 1024 * 1024) {
        showError('File size exceeds 5MB. Please choose a smaller image.');
        return;
    }

    selectedFile = file;
    console.log('File selected:', file.name, 'Type:', file.type, 'Size:', file.size);

    // Remove any old notices and error messages
    const oldNotice = document.getElementById('heicNotice');
    if (oldNotice) oldNotice.remove();
    const oldError = document.querySelector('.preview-section > div[style*="fee2e2"]');
    if (oldError) oldError.remove();

    // For HEIC, convert to JPEG for preview using server
    if (file.type === 'image/heic' || file.type === 'image/heif') {
        console.log('HEIC file detected - converting to JPEG for preview');

        // Show loading message
        imagePreview.style.display = 'none';
        const heicNotice = document.createElement('div');
        heicNotice.id = 'heicNotice';
        heicNotice.style.cssText = 'padding: 50px 20px; text-align: center; background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); border-radius: 12px; margin-bottom: 20px; color: white;';
        heicNotice.innerHTML = `
            <p style="font-size: 4rem; margin-bottom: 15px; filter: drop-shadow(2px 2px 4px rgba(0,0,0,0.2));">🔄</p>
            <p style="font-size: 1.2rem; font-weight: 600; margin-bottom: 8px;">Converting HEIC image...</p>
            <p style="font-size: 0.9rem; opacity: 0.9;">${file.name}</p>
        `;
        previewSection.insertBefore(heicNotice, previewSection.firstChild);
        showSection('preview');

        // Convert HEIC to JPEG using server endpoint
        const formData = new FormData();
        formData.append('image', file);

        fetch(`${API_BASE_URL}/convert-preview`, {
            method: 'POST',
            body: formData
        })
        .then(response => {
            if (!response.ok) {
                throw new Error('Conversion failed');
            }
            return response.blob();
        })
        .then(jpegBlob => {
            console.log('HEIC converted successfully');

            // Remove loading notice
            const notice = document.getElementById('heicNotice');
            if (notice) notice.remove();

            // Read the converted JPEG
            const reader = new FileReader();
            reader.onload = (e) => {
                imageDataURL = e.target.result;
                imagePreview.style.display = 'block';
                imagePreview.src = imageDataURL;
                console.log('HEIC image converted and displayed');
            };
            reader.readAsDataURL(jpegBlob);
        })
        .catch(error => {
            console.error('HEIC conversion failed:', error);

            // Update notice to show error with fallback
            const notice = document.getElementById('heicNotice');
            if (notice) {
                notice.style.background = 'linear-gradient(135deg, #f59e0b 0%, #ea580c 100%)';
                notice.innerHTML = `
                    <p style="font-size: 4rem; margin-bottom: 15px; filter: drop-shadow(2px 2px 4px rgba(0,0,0,0.2));">📸</p>
                    <p style="font-size: 1.2rem; font-weight: 600; margin-bottom: 8px;">HEIC Image Loaded</p>
                    <p style="font-size: 0.9rem; opacity: 0.9; margin-bottom: 5px;">${file.name}</p>
                    <p style="font-size: 0.85rem; opacity: 0.8;">${(file.size / (1024 * 1024)).toFixed(2)} MB</p>
                    <div style="margin-top: 20px; padding: 12px 20px; background: rgba(255,255,255,0.2); border-radius: 8px; display: inline-block;">
                        <p style="font-size: 0.9rem; margin: 0;">✅ Ready for analysis</p>
                        <p style="font-size: 0.8rem; margin-top: 5px; opacity: 0.9;">Preview conversion failed, but analysis will work</p>
                    </div>
                `;
            }
        });
    } else {
        // Show preview for non-HEIC images
        const reader = new FileReader();
        reader.onload = (e) => {
            imageDataURL = e.target.result;
            console.log('Image loaded, data URL length:', imageDataURL ? imageDataURL.length : 0);

            // Show normal image preview
            imagePreview.style.display = 'block';
            imagePreview.src = imageDataURL;

            // Add error handler to catch load failures
            /*imagePreview.onerror = function() {
                console.error('Failed to load image preview');
                imagePreview.style.display = 'none';
                const errorNotice = document.createElement('div');
                errorNotice.style.cssText = 'padding: 40px; text-align: center; background: #fee2e2; border-radius: 12px; margin-bottom: 20px;';
                errorNotice.innerHTML = `
                    <!--<<p style="font-size: 3rem; margin-bottom: 10px;">⚠️</p>
                    p style="color: #991b1b;">Unable to preview image</p>
                    <p style="color: #9ca3af; font-size: 0.9rem; margin-top: 5px;">You can still analyze it</p>-->
                `;
                previewSection.insertBefore(errorNotice, previewSection.firstChild);
            };
*/
            showSection('preview');

        };

        reader.onerror = function() {
            showError('Failed to read image file. Please try again.');
        };

        reader.readAsDataURL(file);
    }
}

// Analyze Image
async function analyzeImage() {
    if (!selectedFile && !imageURL) {
        showError('Please select an image or enter a URL first.');
        return;
    }

    showSection('loading');

    try {
        let response;

        if (inputMode === 'url' && imageURL) {
            // Send URL as JSON
            response = await fetch(`${API_BASE_URL}/analyze`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify({ image_url: imageURL })
            });
        } else {
            // Send file as FormData
            const formData = new FormData();
            formData.append('image', selectedFile);

            response = await fetch(`${API_BASE_URL}/analyze`, {
                method: 'POST',
                body: formData
            });
        }

        const data = await response.json();

        if (!response.ok) {
            throw new Error(data.error || 'Analysis failed');
        }

        displayResults(data);
    } catch (error) {
        console.error('Analysis error:', error);
        showError(error.message || 'Failed to analyze image. Please try again.');
    }
}

// Display Results
function displayResults(data) {
    // Display the uploaded image in results
    const resultImage = document.getElementById('resultImage');

    // Display the image (HEIC should already be converted to JPEG in imageDataURL)
    if (imageDataURL) {
        resultImage.style.display = 'block';
        resultImage.src = imageDataURL;

        // Add error handler just in case
        resultImage.onerror = function() {
            resultImage.style.display = 'none';
            const placeholder = document.createElement('div');
            placeholder.style.cssText = 'padding: 60px; text-align: center; background: #f3f4f6; border-radius: 12px; margin-bottom: 20px;';
            placeholder.innerHTML = `
                <p style="font-size: 4rem; margin-bottom: 10px;">🍽️</p>
                <p style="color: #6b7280;">Image analyzed successfully</p>
                <p style="color: #9ca3af; font-size: 0.9rem; margin-top: 5px;">Preview not available</p>
            `;
            resultImage.parentElement.innerHTML = '';
            resultImage.parentElement.appendChild(placeholder);
        };
    } else {
        // No image data available, show placeholder
        resultImage.style.display = 'none';
        const placeholder = document.createElement('div');
        placeholder.style.cssText = 'padding: 60px; text-align: center; background: #f3f4f6; border-radius: 12px; margin-bottom: 20px;';
        placeholder.innerHTML = `
            <p style="font-size: 4rem; margin-bottom: 10px;">🍽️</p>
            <p style="color: #6b7280;">Image analyzed successfully</p>
        `;
        resultImage.parentElement.innerHTML = '';
        resultImage.parentElement.appendChild(placeholder);
    }

    // Update description and serving size
    document.getElementById('description').textContent = data.description || 'Food item';
    document.getElementById('servingSize').textContent = data.serving_size ? `Serving Size: ${data.serving_size}` : '';

    // Update nutrition values
    document.getElementById('calories').textContent = data.calories || '-';
    document.getElementById('protein').textContent = data.protein_g ? `${data.protein_g}g` : '-';
    document.getElementById('fat').textContent = data.fat_g ? `${data.fat_g}g` : '-';
    document.getElementById('satFat').textContent = data.saturated_fat_g ? `${data.saturated_fat_g}g` : '-';
    document.getElementById('carbs').textContent = data.carbohydrates_g ? `${data.carbohydrates_g}g` : '-';
    document.getElementById('fiber').textContent = data.fiber_g ? `${data.fiber_g}g` : '-';
    document.getElementById('sugar').textContent = data.sugar_g ? `${data.sugar_g}g` : '-';
    document.getElementById('sodium').textContent = data.sodium_mg ? `${data.sodium_mg}mg` : '-';
    document.getElementById('cholesterol').textContent = data.cholesterol_mg ? `${data.cholesterol_mg}mg` : '-';

    // Update additional information
    const additionalInfo = document.getElementById('additionalInfo');
    let hasAdditionalInfo = false;

    // Ingredients
    const ingredientsList = document.getElementById('ingredients');
    ingredientsList.innerHTML = '';
    if (data.ingredients && data.ingredients.length > 0) {
        hasAdditionalInfo = true;
        data.ingredients.forEach(ingredient => {
            const li = document.createElement('li');
            li.textContent = ingredient;
            ingredientsList.appendChild(li);
        });
    } else {
        ingredientsList.innerHTML = '<li>Not detected</li>';
    }

    // Allergens
    const allergensList = document.getElementById('allergens');
    allergensList.innerHTML = '';
    if (data.allergens && data.allergens.length > 0) {
        hasAdditionalInfo = true;
        data.allergens.forEach(allergen => {
            const li = document.createElement('li');
            li.textContent = allergen;
            allergensList.appendChild(li);
        });
    } else {
        allergensList.innerHTML = '<li>None detected</li>';
    }

    // Health notes
    const healthNotes = document.getElementById('healthNotes');
    if (data.health_notes) {
        hasAdditionalInfo = true;
        healthNotes.textContent = data.health_notes;
    } else {
        healthNotes.textContent = 'No additional health notes available.';
    }

    // Show/hide additional info section
    additionalInfo.style.display = hasAdditionalInfo ? 'block' : 'none';

    // Update confidence
    if (data.confidence) {
        const confidencePercent = Math.round(data.confidence * 100);
        document.getElementById('confidence').textContent = `Analysis Confidence: ${confidencePercent}%`;
    } else {
        document.getElementById('confidence').textContent = '';
    }

    // Display raw JSON
    document.getElementById('jsonOutput').textContent = JSON.stringify(data, null, 2);

    showSection('results');
}

// Show Error
function showError(message) {
    errorMessage.textContent = message;
    showSection('error');
}

// Section Management
function showSection(section) {
    // Hide all sections
    uploadArea.style.display = 'none';
    previewSection.style.display = 'none';
    loadingSection.style.display = 'none';
    resultsSection.style.display = 'none';
    errorSection.style.display = 'none';

    // Show requested section
    switch(section) {
        case 'upload':
            uploadArea.style.display = 'block';
            break;
        case 'preview':
            previewSection.style.display = 'block';
            break;
        case 'loading':
            loadingSection.style.display = 'block';
            break;
        case 'results':
            resultsSection.style.display = 'block';
            break;
        case 'error':
            errorSection.style.display = 'block';
            break;
    }
}

// Reset Upload
function resetUpload() {
    selectedFile = null;
    imageDataURL = null;
    imageURL = null;
    fileInput.value = '';
    urlInput.value = '';
    imagePreview.src = '';
    imagePreview.style.display = 'block';

    // Remove HEIC notice if it exists
    const heicNotice = document.getElementById('heicNotice');
    if (heicNotice) heicNotice.remove();

    // Show appropriate input area based on current mode
    if (inputMode === 'file') {
        showSection('upload');
    } else {
        uploadArea.style.display = 'none';
        urlInputArea.style.display = 'block';
    }
}

// Initial state
showSection('upload');
