package helper

import "example/FirstApi/internal/database"

// QueryRows executes a query and returns []map[string]interface{}
func QueryRows(query string, args ...interface{}) ([]map[string]interface{}, error) {
    rows, err := database.DB.Query(query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    columns, err := rows.Columns()
    if err != nil {
        return nil, err
    }

    result := []map[string]interface{}{}

    for rows.Next() {
        values := make([]interface{}, len(columns))
        valuePtrs := make([]interface{}, len(columns))

        for i := range columns {
            valuePtrs[i] = &values[i]
        }

        if err := rows.Scan(valuePtrs...); err != nil {
            return nil, err
        }

        rowMap := make(map[string]interface{}, len(columns))
        for i, col := range columns {
            val := values[i]
            // Convert []byte to string for better usability
            if b, ok := val.([]byte); ok {
                val = string(b)
            }
            rowMap[col] = val
        }

        result = append(result, rowMap)
    }

    // Check for errors from iteration
    if err := rows.Err(); err != nil {
        return nil, err
    }

    return result, nil
}