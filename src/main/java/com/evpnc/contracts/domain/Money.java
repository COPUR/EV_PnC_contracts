package com.evpnc.contracts.domain;

import java.math.BigDecimal;
import java.math.RoundingMode;
import java.util.Currency;
import java.util.Objects;

public record Money(BigDecimal amount, Currency currency) {
    public Money {
        Objects.requireNonNull(amount, "amount");
        Objects.requireNonNull(currency, "currency");
    }

    public Money add(Money other) {
        if (!currency.equals(other.currency)) {
            throw new IllegalArgumentException("currency mismatch");
        }
        return new Money(amount.add(other.amount), currency);
    }

    public Money convert(FxRate rate) {
        if (!currency.equals(rate.base())) {
            throw new IllegalArgumentException("exchange rate does not match currency");
        }
        int digits = Math.max(0, rate.quote().getDefaultFractionDigits());
        return new Money(amount.multiply(rate.rate()).setScale(digits, RoundingMode.HALF_EVEN), rate.quote());
    }
}
