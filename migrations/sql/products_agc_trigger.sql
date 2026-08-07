-- Trigger: product_agc_trigger_before on public.products_agc

-- DROP TRIGGER products_agc_trigger_before ON public.products_agc;


CREATE TRIGGER product_agc_before
  BEFORE INSERT OR UPDATE
  ON public.products_agc
  FOR EACH ROW
  EXECUTE PROCEDURE public.products_agc_process();

