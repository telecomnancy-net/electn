export const MAX_CSV_BYTES = 400 * 1024;

export interface CsvReadResult {
	csv: string;
	error: string;
}

// readCsvFile reads an uploaded CSV and enforces the same 400 KB limit as the
// backend, so the error is shown before sending the request.
export async function readCsvFile(value: FormDataEntryValue | null): Promise<CsvReadResult> {
	if (!value || typeof value === 'string' || value.size === 0) {
		return { csv: '', error: 'Sélectionnez un fichier CSV.' };
	}
	if (value.size > MAX_CSV_BYTES) {
		return { csv: '', error: 'Le fichier dépasse 400 Ko.' };
	}

	const csv = await value.text();
	if (!csv.trim()) {
		return { csv: '', error: 'Le fichier CSV est vide.' };
	}

	return { csv, error: '' };
}
