package com.evpnc.contracts.domain;

import java.math.BigDecimal;
import java.time.Instant;
import java.util.Currency;
import java.util.Objects;

public record FxRate(Currency base, Currency quote, BigDecimal rate, Instant effectiveAt) {
    public FxRate {
        Objects.requireNonNull(base, "base");
        Objects.requireNonNull(quote, "quote");
        Objects.requireNonNull(rate, "rate");
        Objects.requireNonNull(effectiveAt, "effectiveAt");
        if (rate.signum() <= 0) {
            throw new IllegalArgumentException("exchange rate must be positive");
        }
    }
}
