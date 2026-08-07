-- DROP FUNCTION int_to_roman(n int);

CREATE OR REPLACE FUNCTION int_to_roman(n int)
RETURNS text
LANGUAGE plpgsql
IMMUTABLE
STRICT
AS $$
DECLARE
	result text := '';
	vals int[] := ARRAY[1000,900,500,400,100,90,50,40,10,9,5,4,1];
	syms text[] := ARRAY['M','CM','D','CD','C','XC','L','XL','X','IX','V','IV','I'];
	i int;
	num int := n;
BEGIN
	IF n <= 0 THEN
		RETURN NULL;
	END IF;

	FOR i IN 1..array_length(vals, 1) LOOP
		WHILE num >= vals[i] LOOP
			result := result || syms[i];
			num := num - vals[i];
		END LOOP;
	END LOOP;

	RETURN result;
END;
$$;
