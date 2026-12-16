export function formatSize(bytes: number): string {
    const unit = 1024
    if (bytes < unit) {
        return `${bytes} B`
    }
    const units = ['KB', 'MB', 'GB', 'TB', 'PB', 'EB']
    let value = bytes / unit
    let unitIndex = 0
    while (value >= unit && unitIndex < units.length - 1) {
        value /= unit
        unitIndex++
    }
    return `${value.toFixed(1)} ${units[unitIndex]}`
}
