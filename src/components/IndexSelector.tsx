import React, { useState, useEffect, useRef } from 'react';

import { isFetchError } from '@grafana/runtime';
import { Alert, Combobox, type ComboboxOption } from '@grafana/ui';

import { useDatasource } from './QueryEditor/ElasticsearchQueryContext';

interface Props {
  value?: string;
  onChange: (value: string | undefined) => void;
  placeholder?: string;
}

const DEFAULT_INDEX_VALUE = '';

export const IndexSelector = ({ value, onChange, placeholder }: Props) => {
  const datasource = useDatasource();
  const [indices, setIndices] = useState<Array<ComboboxOption<string>>>([]);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const selectedValue = useRef(value || undefined);

  useEffect(() => {
    selectedValue.current = value || undefined;
  }, [value]);

  useEffect(() => {
    const loadIndices = async () => {
      setIsLoading(true);
      setError(null);
      try {
        const indexList = await datasource.getIndices();

        if (indexList.length === 0) {
          setError('No indices found. Check your Elasticsearch connection and permissions.');
        }

        // Add a default option at the top
        const options: Array<ComboboxOption<string>> = [
          {
            label: '(Use datasource default index)',
            value: DEFAULT_INDEX_VALUE,
            description: 'Use the default index pattern from datasource settings',
          },
          ...indexList.map((index: string) => ({
            label: index,
            value: index,
          })),
        ];
        setIndices(options);
      } catch (err) {
        const errorMessage = isFetchError(err)
          ? err.data?.error?.reason || err.data?.message || err.statusText || 'Unknown error'
          : err instanceof Error
            ? err.message
            : 'Unknown error';
        setError(`Failed to load indices: ${errorMessage}`);
        setIndices([
          {
            label: '(Use datasource default index)',
            value: DEFAULT_INDEX_VALUE,
            description: 'Use the default index pattern from datasource settings',
          },
        ]);
      } finally {
        setIsLoading(false);
      }
    };

    loadIndices();
  }, [datasource]);

  const handleChange = (option: ComboboxOption<string> | null) => {
    const nextValue = option?.value || undefined;
    // Combobox can repeat a selection before Grafana propagates the updated query value.
    if (nextValue !== selectedValue.current) {
      selectedValue.current = nextValue;
      onChange(nextValue);
    }
  };

  return (
    <>
      {error && <Alert severity="warning" title={error} />}
      <Combobox
        value={value || DEFAULT_INDEX_VALUE}
        onChange={handleChange}
        options={indices}
        placeholder={placeholder || 'Select index or enter custom value'}
        isClearable={true}
        createCustomValue={true}
        loading={isLoading}
      />
    </>
  );
};
