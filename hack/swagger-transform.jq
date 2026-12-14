# Adjusts the upstream Config API spec before go-swagger generates the client.

# controller-gen cannot build a CRD schema from strfmt.DateTime, so timestamps
# stay plain strings.
walk(if type == "object" and .format == "date-time" then del(.format) else . end)

# controller-gen marks every field without omitempty as required, and
# go-swagger leaves omitempty off array fields.
| walk(
    if type == "object" and .type == "object" and (.properties | type) == "object"
    then .properties |= map_values(. + {"x-omitempty": true})
    else . end
  )

# The deprecated label_replace has an empty schema, which go-swagger types as
# interface{} and controller-gen cannot turn into a CRD schema.
| del(.definitions.configv1RollupRule.properties.label_replace)
