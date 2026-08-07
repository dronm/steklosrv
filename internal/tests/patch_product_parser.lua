counter = 1

request = function()
	local id = counter
	counter = counter + 1

	if counter > 1000 then
		counter = 1
	end

	local body = string.format('{"name":"wrk updated supplier %d"}', id)

	return wrk.format(
		"PATCH",
		string.format("/api/product-parsers/%d", id),
		{
			["Content-Type"] = "application/json"
		},
		body
	)
end

