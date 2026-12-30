package com.evpnc.contracts.domain;

public record SessionId(String value) {
    public SessionId {
        if (value == null || value.isBlank()) {
            throw new IllegalArgumentException("session identifier is required");
        }
    }
}
